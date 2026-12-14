package ip_validation

import (
	"log/slog"
	"net/netip"

	"github.com/samber/lo"

	authModel "github.com/rendau/ruto/internal/domain/auth/model"
	rootModel "github.com/rendau/ruto/internal/domain/root/model"
	"github.com/rendau/ruto/internal/infra/clientip"
	"github.com/rendau/ruto/internal/service/gw/service/auth/model"
)

type Authorizer struct {
	allowed  []netip.Prefix
	clientIP *clientip.Resolver
}

func New(conf *authModel.AuthMethodIPValidation, clientIP *clientip.Resolver) *Authorizer {
	allowed := lo.FilterMap(conf.AllowedIps, func(item authModel.AuthMethodIPValidationItem, _ int) (netip.Prefix, bool) {
		prefix, err := rootModel.ParseClientPrefix(item.Ip)
		if err != nil {
			slog.Warn("ip_validation: skip invalid allowed ip: " + item.Ip)
			return netip.Prefix{}, false
		}
		return prefix, true
	})

	return &Authorizer{
		allowed:  allowed,
		clientIP: clientIP,
	}
}

func (a *Authorizer) Authorize(req *model.AuthRequest) model.Result {
	clientIP := a.clientIP.ClientIP(req)
	if a.checkIP(clientIP) {
		return model.Allowed
	}

	slog.Warn(
		"ip_validation: access denied",
		"forwarded_for", lo.Map(req.ExtractForwardedFor(), func(ip netip.Addr, _ int) string { return ip.String() }),
		"real_ip", req.ExtractRealIP().String(),
		"cf_connecting_ip", req.ExtractCfConnectingIP().String(),
		"client_ip", clientIP.String(),
		"allowed_ips", lo.Map(a.allowed, func(prefix netip.Prefix, _ int) string { return prefix.String() }),
		"trusted_proxy_addresses", lo.Map(a.clientIP.Trusted(), func(ip netip.Prefix, _ int) string { return ip.String() }),
		"remote_addr", req.RemoteAddr,
	)

	return model.Denied
}

func (a *Authorizer) checkIP(ip netip.Addr) bool {
	if !ip.IsValid() {
		return false
	}
	ip = ip.Unmap().WithZone("")
	return lo.ContainsBy(a.allowed, func(prefix netip.Prefix) bool { return prefix.Contains(ip) })
}
