package usr

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"net/netip"
	"strings"
	"time"

	sessionModel "github.com/rendau/ruto/internal/domain/session/model"
	"github.com/rendau/ruto/internal/domain/usr/model"
	"github.com/rendau/ruto/internal/errs"
)

var errUsernameExists = errs.ErrFull{
	Err:  errs.UsernameExists,
	Desc: "username is already taken",
	Fields: map[string]string{
		"username": "already exists",
	},
}

var errCurrentPasswordRequired = errs.ErrFull{
	Err:  errs.PasswordRequired,
	Desc: "current password is required to set a new one",
	Fields: map[string]string{
		"current_password": "required",
	},
}

var errCurrentPasswordMismatch = errs.ErrFull{
	Err:  errs.PasswordMismatch,
	Desc: "current password is incorrect",
	Fields: map[string]string{
		"current_password": "incorrect",
	},
}

type Usecase struct {
	svc        ServiceI
	sessionSvc SessionServiceI
	throttle   *loginThrottle
}

func New(srv ServiceI, sessionSvc SessionServiceI) *Usecase {
	return &Usecase{
		svc:        srv,
		sessionSvc: sessionSvc,
		throttle:   newLoginThrottle(time.Now),
	}
}

func tooManyAttempts(left time.Duration) error {
	minutes := int((left + time.Minute - 1) / time.Minute)
	wait := fmt.Sprintf("%d minutes", minutes)
	if minutes == 1 {
		wait = "1 minute"
	}
	return errs.ErrFull{
		Err:  errs.TooManyAttempts,
		Desc: "too many failed sign-in attempts, try again in " + wait,
	}
}

// Login checks a username and password from the client at clientIP (invalid
// when unknown) and returns an admin token.
func (u *Usecase) Login(ctx context.Context, username, password string, clientIP netip.Addr) (string, error) {
	username = strings.TrimSpace(username)

	if left := u.throttle.Blocked(username, clientIP); left > 0 {
		return "", tooManyAttempts(left)
	}

	item, found, err := u.svc.AuthByUsernamePassword(ctx, username, password)
	if err != nil {
		return "", fmt.Errorf("svc.AuthByUsernamePassword: %w", err)
	}
	if !found {
		u.throttle.Failed(username, clientIP)
		return "", errs.NotAuthorized
	}
	u.throttle.Succeeded(username, clientIP)
	if !item.Active {
		return "", errs.NotAuthorized
	}

	token, err := u.sessionSvc.CreateToken(item.Id, u.svc.PasswordVersion(item))
	if err != nil {
		return "", fmt.Errorf("sessionSvc.CreateToken: %w", err)
	}

	return token, nil
}

// SessionFromToken authenticates an admin token. As with api keys, the
// session is built from the live user record, and the token must carry the
// fingerprint of the current password: changing the password, deactivating
// the user or taking rights away ends every session issued before at once.
func (u *Usecase) SessionFromToken(ctx context.Context, token string) (*sessionModel.Session, error) {
	usrId, passwordVersion, err := u.sessionSvc.ParseToken(token)
	if err != nil {
		return nil, errs.NotAuthorized
	}

	item, found, err := u.svc.Get(ctx, usrId, false)
	if err != nil {
		return nil, fmt.Errorf("svc.Get: %w", err)
	}
	if !found || !item.Active {
		return nil, errs.NotAuthorized
	}
	if subtle.ConstantTimeCompare([]byte(u.svc.PasswordVersion(item)), []byte(passwordVersion)) != 1 {
		return nil, errs.NotAuthorized
	}

	return &sessionModel.Session{
		Id:      item.Id,
		Admin:   item.IsAdmin,
		AllApps: item.AllApps,
		AppIds:  item.AppIds,
	}, nil
}

func (u *Usecase) BootstrapStatus(ctx context.Context) (bool, error) {
	hasAny, err := u.svc.HasAny(ctx)
	if err != nil {
		return false, fmt.Errorf("svc.HasAny: %w", err)
	}
	return !hasAny, nil
}

func (u *Usecase) GetProfile(ctx context.Context) (*model.Usr, error) {
	if !u.sessionSvc.CtxIsAuthorized(ctx) {
		return nil, errs.NotAuthorized
	}
	extractedSession := u.sessionSvc.FromContext(ctx)

	item, _, err := u.svc.Get(ctx, extractedSession.Id, true)
	if err != nil {
		return nil, fmt.Errorf("svc.Get: %w", err)
	}
	if !item.Active {
		return nil, errs.NotAuthorized
	}

	item.Password = ""

	return item, nil
}

func (u *Usecase) UpdateProfile(ctx context.Context, req *UpdateProfileReq) error {
	if !u.sessionSvc.CtxIsAuthorized(ctx) {
		return errs.NotAuthorized
	}
	extractedSession := u.sessionSvc.FromContext(ctx)
	if req == nil {
		return errs.InvalidRequest
	}

	item, _, err := u.svc.Get(ctx, extractedSession.Id, true)
	if err != nil {
		return fmt.Errorf("svc.Get: %w", err)
	}
	if !item.Active {
		return errs.NotAuthorized
	}
	if req.Name == nil && req.Password == nil {
		return errs.InvalidRequest
	}

	edit := &model.Edit{
		Name:     req.Name,
		Password: req.Password,
	}

	if err = u.validateEdit(edit, false); err != nil {
		return err
	}

	// a stolen session alone must not be enough to take the account over
	if edit.Password != nil {
		if req.CurrentPassword == nil || *req.CurrentPassword == "" {
			return errCurrentPasswordRequired
		}
		ok, err := u.svc.PasswordMatches(item, *req.CurrentPassword)
		if err != nil {
			return fmt.Errorf("svc.PasswordMatches: %w", err)
		}
		if !ok {
			return errCurrentPasswordMismatch
		}
	}

	if err = u.svc.Update(ctx, extractedSession.Id, edit); err != nil {
		return fmt.Errorf("svc.Update: %w", err)
	}

	return nil
}

func (u *Usecase) List(ctx context.Context, pars *model.ListReq) ([]*model.Usr, int64, error) {
	if !u.sessionSvc.CtxIsAuthorized(ctx) {
		return nil, 0, errs.NotAuthorized
	}

	items, tCount, err := u.svc.List(ctx, pars)
	if err != nil {
		return nil, 0, fmt.Errorf("svc.List: %w", err)
	}

	for i := range items {
		items[i].Password = ""
	}

	return items, tCount, nil
}

func (u *Usecase) Get(ctx context.Context, id int64) (*model.Usr, error) {
	if !u.sessionSvc.CtxIsAuthorized(ctx) {
		return nil, errs.NotAuthorized
	}

	if id == 0 {
		return nil, errs.IdRequired
	}

	item, _, err := u.svc.Get(ctx, id, true)
	if err != nil {
		return nil, fmt.Errorf("svc.Get: %w", err)
	}

	item.Password = ""

	return item, nil
}

func (u *Usecase) Create(ctx context.Context, obj *model.Edit) (int64, error) {
	if obj == nil {
		obj = &model.Edit{}
	}

	extractedSession := u.sessionSvc.FromContext(ctx)
	if extractedSession.IsAuthorized() && !u.sessionSvc.CtxIsAdmin(ctx) {
		return 0, errs.NoPermission
	}
	if !extractedSession.IsAuthorized() {
		hasAny, err := u.svc.HasAny(ctx)
		if err != nil {
			return 0, fmt.Errorf("svc.HasAny: %w", err)
		}
		if hasAny {
			return 0, errs.NotAuthorized
		}
		obj.IsAdmin = new(true)
		obj.Active = new(true)
	}

	if err := u.validateEdit(obj, true); err != nil {
		return 0, err
	}

	newId, err := u.svc.Create(ctx, obj)
	if err != nil {
		if errors.Is(err, errs.UsernameExists) {
			return 0, errUsernameExists
		}
		return 0, fmt.Errorf("svc.Create: %w", err)
	}

	return newId, nil
}

func (u *Usecase) Update(ctx context.Context, id int64, obj *model.Edit) error {
	if !u.sessionSvc.CtxIsAdmin(ctx) {
		return errs.NoPermission
	}

	if id == 0 {
		return errs.IdRequired
	}

	if err := u.validateEdit(obj, false); err != nil {
		return err
	}

	if err := u.svc.Update(ctx, id, obj); err != nil {
		if errors.Is(err, errs.UsernameExists) {
			return errUsernameExists
		}
		return fmt.Errorf("svc.Update: %w", err)
	}

	if obj.Password != nil {
		username := ""
		if obj.Username != nil {
			username = *obj.Username
		} else {
			item, _, err := u.svc.Get(ctx, id, true)
			if err != nil {
				return fmt.Errorf("svc.Get: %w", err)
			}
			username = item.Username
		}
		u.throttle.Forget(username)
	}

	return nil
}

func (u *Usecase) Delete(ctx context.Context, id int64) error {
	if !u.sessionSvc.CtxIsAdmin(ctx) {
		return errs.NoPermission
	}

	if id == 0 {
		return errs.IdRequired
	}

	if err := u.svc.Delete(ctx, id); err != nil {
		return fmt.Errorf("svc.Delete: %w", err)
	}
	return nil
}

func (u *Usecase) validateEdit(obj *model.Edit, forCreate bool) error {
	if obj == nil {
		return errs.InvalidRequest
	}

	// Name
	if forCreate && obj.Name == nil {
		return errs.NameRequired
	}
	if obj.Name != nil {
		*obj.Name = strings.TrimSpace(*obj.Name)
		if *obj.Name == "" {
			return errs.NameRequired
		}
	}

	// Username
	if forCreate && obj.Username == nil {
		return errs.UsernameRequired
	}
	if obj.Username != nil {
		*obj.Username = strings.TrimSpace(*obj.Username)
		if *obj.Username == "" {
			return errs.UsernameRequired
		}
	}

	// Password
	if forCreate && obj.Password == nil {
		return errs.PasswordRequired
	}
	if obj.Password != nil {
		*obj.Password = strings.TrimSpace(*obj.Password)
		if *obj.Password == "" {
			return errs.PasswordRequired
		}
	}
	return nil
}
