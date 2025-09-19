package service

import (
    "context"
    "fmt"
)

type SimpleOAuthVerifier struct{}

func (v *SimpleOAuthVerifier) Verify(ctx context.Context, provider string, token string) (OAuthUserInfo, error) {
    if token == "" {
        return OAuthUserInfo{}, fmt.Errorf("token kosong")
    }

    return OAuthUserInfo{
        ProviderID: "12345",
        Name:       "Dummy User",
        Email:      "dummy@example.com",
        Image:      "https://dummy.com/avatar.png",
    }, nil
}
