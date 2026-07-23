package admin

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type adminSettingTurnstileVerifierStub struct {
	called    int
	secretKey string
}

func (s *adminSettingTurnstileVerifierStub) VerifyToken(_ context.Context, secretKey, _, _ string) (*service.TurnstileVerifyResponse, error) {
	s.called++
	s.secretKey = secretKey
	return &service.TurnstileVerifyResponse{ErrorCodes: []string{"invalid-input-response"}}, nil
}

func TestSettingHandler_GetSettings_ExposesRegistrationPolicyFields(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &settingHandlerRepoStub{
		values: map[string]string{
			service.SettingKeyRegistrationEmailSuffixBlacklist: `["@BLOCKED.COM","*.spam.example"]`,
			service.SettingKeyRegistrationTurnstileEnabled:     "true",
		},
	}
	svc := service.NewSettingService(repo, &config.Config{})
	handler := NewSettingHandler(svc, nil, nil, nil, nil, nil, nil)

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodGet, "/api/v1/admin/settings", nil)

	handler.GetSettings(ctx)

	require.Equal(t, http.StatusOK, recorder.Code)
	var resp response.Response
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &resp))
	data, ok := resp.Data.(map[string]any)
	require.True(t, ok)
	require.Equal(t, []any{"@blocked.com", "*.spam.example"}, data["registration_email_suffix_blacklist"])
	require.Equal(t, true, data["registration_turnstile_enabled"])
}

func TestSettingHandler_UpdateSettings_PersistsRegistrationPolicyFields(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &settingHandlerRepoStub{values: map[string]string{}}
	svc := service.NewSettingService(repo, &config.Config{})
	verifier := &adminSettingTurnstileVerifierStub{}
	turnstileService := service.NewTurnstileService(svc, verifier)
	handler := NewSettingHandler(svc, nil, turnstileService, nil, nil, nil, nil)

	body := map[string]any{
		"registration_email_suffix_blacklist": []string{"BLOCKED.COM", "*.SPAM.EXAMPLE"},
		"registration_turnstile_enabled":      true,
		"turnstile_site_key":                  "site-key",
		"turnstile_secret_key":                "secret-key",
	}
	rawBody, err := json.Marshal(body)
	require.NoError(t, err)

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPut, "/api/v1/admin/settings", bytes.NewReader(rawBody))
	ctx.Request.Header.Set("Content-Type", "application/json")

	handler.UpdateSettings(ctx)

	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	require.Equal(t, `["@blocked.com","*.spam.example"]`, repo.values[service.SettingKeyRegistrationEmailSuffixBlacklist])
	require.Equal(t, "true", repo.values[service.SettingKeyRegistrationTurnstileEnabled])
	require.Equal(t, "site-key", repo.values[service.SettingKeyTurnstileSiteKey])
	require.Equal(t, "secret-key", repo.values[service.SettingKeyTurnstileSecretKey])
	require.Equal(t, 1, verifier.called)
	require.Equal(t, "secret-key", verifier.secretKey)

	var resp response.Response
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &resp))
	data, ok := resp.Data.(map[string]any)
	require.True(t, ok)
	require.Equal(t, []any{"@blocked.com", "*.spam.example"}, data["registration_email_suffix_blacklist"])
	require.Equal(t, true, data["registration_turnstile_enabled"])
}

func TestSettingHandler_UpdateSettings_PreservesRegistrationPolicyFieldsWhenOmitted(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &settingHandlerRepoStub{values: map[string]string{
		service.SettingKeyRegistrationEmailSuffixBlacklist: `["@blocked.example"]`,
		service.SettingKeyRegistrationTurnstileEnabled:     "true",
		service.SettingKeyTurnstileSiteKey:                 "site-key",
		service.SettingKeyTurnstileSecretKey:               "secret-key",
	}}
	svc := service.NewSettingService(repo, &config.Config{})
	handler := NewSettingHandler(svc, nil, service.NewTurnstileService(svc, &adminSettingTurnstileVerifierStub{}), nil, nil, nil, nil)

	body := map[string]any{
		"turnstile_site_key": "site-key",
	}
	rawBody, err := json.Marshal(body)
	require.NoError(t, err)

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPut, "/api/v1/admin/settings", bytes.NewReader(rawBody))
	ctx.Request.Header.Set("Content-Type", "application/json")

	handler.UpdateSettings(ctx)

	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	require.Equal(t, `["@blocked.example"]`, repo.values[service.SettingKeyRegistrationEmailSuffixBlacklist])
	require.Equal(t, "true", repo.values[service.SettingKeyRegistrationTurnstileEnabled])
}

func TestSettingHandler_UpdateSettings_AllowsExplicitRegistrationPolicyDisableAndClear(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &settingHandlerRepoStub{values: map[string]string{
		service.SettingKeyRegistrationEmailSuffixBlacklist: `["@blocked.example"]`,
		service.SettingKeyRegistrationTurnstileEnabled:     "true",
	}}
	svc := service.NewSettingService(repo, &config.Config{})
	handler := NewSettingHandler(svc, nil, nil, nil, nil, nil, nil)

	body := map[string]any{
		"registration_email_suffix_blacklist": []string{},
		"registration_turnstile_enabled":      false,
	}
	rawBody, err := json.Marshal(body)
	require.NoError(t, err)

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPut, "/api/v1/admin/settings", bytes.NewReader(rawBody))
	ctx.Request.Header.Set("Content-Type", "application/json")

	handler.UpdateSettings(ctx)

	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	require.Equal(t, `[]`, repo.values[service.SettingKeyRegistrationEmailSuffixBlacklist])
	require.Equal(t, "false", repo.values[service.SettingKeyRegistrationTurnstileEnabled])
}
