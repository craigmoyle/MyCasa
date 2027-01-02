package route

import (
	"crypto/ecdsa"
	"errors"

	"github.com/IceWhaleTech/CasaOS-Common/external"
	"github.com/IceWhaleTech/CasaOS-Common/utils/jwt"
	"github.com/IceWhaleTech/CasaOS/pkg/config"
)

// validateAccessToken is every JWT check of this service. Refresh tokens are signed with the same key and live
// 7 days; only the issuer tells them apart (jwt.GetAccessToken: "casaos", jwt.GetRefreshToken: "refresh").
func validateAccessToken(token string) (*jwt.Claims, error) {
	valid, claims, err := jwt.Validate(token, func() (*ecdsa.PublicKey, error) { return external.GetPublicKey(config.CommonInfo.RuntimePath) })
	if err != nil {
		return nil, err
	}
	if !valid || claims.Issuer != "casaos" {
		return nil, errors.New("not an access token")
	}
	return claims, nil
}
