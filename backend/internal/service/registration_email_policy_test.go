//go:build unit

package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNormalizeRegistrationEmailSuffixWhitelist(t *testing.T) {
	got, err := NormalizeRegistrationEmailSuffixWhitelist([]string{"example.com", "@EXAMPLE.COM", " @foo.bar ", "*.EDU.CN"})
	require.NoError(t, err)
	require.Equal(t, []string{"@example.com", "@foo.bar", "*.edu.cn"}, got)
}

func TestNormalizeRegistrationEmailSuffixWhitelist_Invalid(t *testing.T) {
	for _, item := range []string{"@invalid_domain", "*.", "*", "*.@", "*.foo"} {
		t.Run(item, func(t *testing.T) {
			_, err := NormalizeRegistrationEmailSuffixWhitelist([]string{item})
			require.Error(t, err)
		})
	}
}

func TestNormalizeRegistrationEmailSuffixBlacklist(t *testing.T) {
	got, err := NormalizeRegistrationEmailSuffixBlacklist([]string{"BLOCKED.COM", " @BLOCKED.COM ", "*.SPAM.EXAMPLE"})
	require.NoError(t, err)
	require.Equal(t, []string{"@blocked.com", "*.spam.example"}, got)
}

func TestParseRegistrationEmailSuffixWhitelist(t *testing.T) {
	got := ParseRegistrationEmailSuffixWhitelist(`["example.com","@foo.bar","*.EDU.CN","@invalid_domain","*.foo"]`)
	require.Equal(t, []string{"@example.com", "@foo.bar", "*.edu.cn"}, got)
}

func TestIsRegistrationEmailSuffixAllowed(t *testing.T) {
	require.True(t, IsRegistrationEmailSuffixAllowed("user@example.com", []string{"@example.com"}))
	require.False(t, IsRegistrationEmailSuffixAllowed("user@sub.example.com", []string{"@example.com"}))
	require.True(t, IsRegistrationEmailSuffixAllowed("user@qq.com", []string{"@qq.com"}))
	require.False(t, IsRegistrationEmailSuffixAllowed("user@sub.qq.com", []string{"@qq.com"}))
	require.True(t, IsRegistrationEmailSuffixAllowed("student@cs.edu.cn", []string{"*.edu.cn"}))
	require.True(t, IsRegistrationEmailSuffixAllowed("student@edu.cn", []string{"*.edu.cn"}))
	require.False(t, IsRegistrationEmailSuffixAllowed("student@foo.cn", []string{"*.edu.cn"}))
	require.True(t, IsRegistrationEmailSuffixAllowed("user@a.com", []string{"@a.com", "*.b.cn"}))
	require.True(t, IsRegistrationEmailSuffixAllowed("user@school.b.cn", []string{"@a.com", "*.b.cn"}))
	require.True(t, IsRegistrationEmailSuffixAllowed("user@b.cn", []string{"@a.com", "*.b.cn"}))
	require.False(t, IsRegistrationEmailSuffixAllowed("user@c.cn", []string{"@a.com", "*.b.cn"}))
	require.False(t, IsRegistrationEmailSuffixAllowed("not-an-email", []string{"@a.com"}))
	require.True(t, IsRegistrationEmailSuffixAllowed("user@any.com", []string{}))
}

func TestIsRegistrationEmailSuffixBlocked(t *testing.T) {
	tests := []struct {
		name      string
		email     string
		blacklist []string
		want      bool
	}{
		{name: "精确匹配", email: "user@blocked.com", blacklist: []string{"@blocked.com"}, want: true},
		{name: "精确匹配忽略大小写", email: "User@BLOCKED.COM", blacklist: []string{" @blocked.com "}, want: true},
		{name: "精确规则不匹配子域", email: "user@sub.blocked.com", blacklist: []string{"@blocked.com"}, want: false},
		{name: "通配规则匹配根域", email: "user@spam.example", blacklist: []string{"*.spam.example"}, want: true},
		{name: "通配规则匹配子域", email: "user@mail.spam.example", blacklist: []string{"*.spam.example"}, want: true},
		{name: "通配规则不匹配相似后缀", email: "user@notspam.example", blacklist: []string{"*.spam.example"}, want: false},
		{name: "显示名称格式 fail-close", email: "User Name <user@blocked.com>", blacklist: []string{"@blocked.com"}, want: true},
		{name: "带艾特的 quoted local fail-close", email: `"user@alias"@blocked.com`, blacklist: []string{"@blocked.com"}, want: true},
		{name: "解析异常时 fail-close", email: "not-an-email", blacklist: []string{"@blocked.com"}, want: true},
		{name: "空黑名单不拦截", email: "user@blocked.com", blacklist: nil, want: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			require.Equal(t, test.want, IsRegistrationEmailSuffixBlocked(test.email, test.blacklist))
		})
	}
}
