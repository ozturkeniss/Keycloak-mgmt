package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/Nerzal/gocloak/v13"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/sirupsen/logrus"
	"keycloak-microservices/internal/config"
)

type KeycloakAuth struct {
	client   *gocloak.GoCloak
	config   *config.KeycloakConfig
	jwtToken string
}

type UserInfo struct {
	Sub               string   `json:"sub"`
	Email             string   `json:"email"`
	Name              string   `json:"name"`
	PreferredUsername string   `json:"preferred_username"`
	Roles             []string `json:"realm_access.roles"`
}

func NewKeycloakAuth(cfg *config.KeycloakConfig) *KeycloakAuth {
	client := gocloak.NewClient(cfg.URL)
	return &KeycloakAuth{
		client: client,
		config: cfg,
	}
}

// Login admin token alır
func (k *KeycloakAuth) LoginAdmin(ctx context.Context) error {
	token, err := k.client.LoginAdmin(ctx, "admin", "admin", k.config.Realm)
	if err != nil {
		return fmt.Errorf("admin login failed: %w", err)
	}
	k.jwtToken = token.AccessToken
	return nil
}

// ValidateToken JWT token'ı doğrular
func (k *KeycloakAuth) ValidateToken(tokenString string) (*UserInfo, error) {
	ctx := context.Background()

	// Token'ı Keycloak ile doğrula
	result, err := k.client.RetrospectToken(ctx, tokenString, k.config.ClientID, k.config.ClientSecret, k.config.Realm)
	if err != nil {
		return nil, fmt.Errorf("token introspection failed: %w", err)
	}

	if !*result.Active {
		return nil, fmt.Errorf("token is not active")
	}

	// JWT token'ı parse et
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// Keycloak public key'i buradan alınmalı, şimdilik basit validation
		return []byte("dummy-key"), nil
	})

	if err != nil {
		logrus.Warn("JWT parse error, but token is active in Keycloak:", err)
	}

	// UserInfo'yu oluştur
	userInfo := &UserInfo{}
	if claims, ok := token.Claims.(jwt.MapClaims); ok {
		if sub, ok := claims["sub"].(string); ok {
			userInfo.Sub = sub
		}
		if email, ok := claims["email"].(string); ok {
			userInfo.Email = email
		}
		if name, ok := claims["name"].(string); ok {
			userInfo.Name = name
		}
		if username, ok := claims["preferred_username"].(string); ok {
			userInfo.PreferredUsername = username
		}

		// Roller
		if realmAccess, ok := claims["realm_access"].(map[string]interface{}); ok {
			if roles, ok := realmAccess["roles"].([]interface{}); ok {
				for _, role := range roles {
					if roleStr, ok := role.(string); ok {
						userInfo.Roles = append(userInfo.Roles, roleStr)
					}
				}
			}
		}
	} else {
		// Token parse edilemedi ama active, Keycloak'tan user info al
		userInfoResp, err := k.client.GetUserInfo(ctx, tokenString, k.config.Realm)
		if err != nil {
			return nil, fmt.Errorf("failed to get user info: %w", err)
		}

		userInfoBytes, _ := json.Marshal(userInfoResp)
		json.Unmarshal(userInfoBytes, userInfo)
	}

	return userInfo, nil
}

// AuthMiddleware Gin middleware
func (k *KeycloakAuth) AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(401, gin.H{"error": "Authorization header required"})
			c.Abort()
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == authHeader {
			c.JSON(401, gin.H{"error": "Bearer token required"})
			c.Abort()
			return
		}

		userInfo, err := k.ValidateToken(tokenString)
		if err != nil {
			c.JSON(401, gin.H{"error": "Invalid token", "details": err.Error()})
			c.Abort()
			return
		}

		// User info'yu context'e ekle
		c.Set("user", userInfo)
		c.Next()
	}
}

// RequireRole belirli bir rol gerektiren middleware
func (k *KeycloakAuth) RequireRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userValue, exists := c.Get("user")
		if !exists {
			c.JSON(403, gin.H{"error": "User not found in context"})
			c.Abort()
			return
		}

		user, ok := userValue.(*UserInfo)
		if !ok {
			c.JSON(403, gin.H{"error": "Invalid user data"})
			c.Abort()
			return
		}

		hasRole := false
		for _, userRole := range user.Roles {
			if userRole == role {
				hasRole = true
				break
			}
		}

		if !hasRole {
			c.JSON(403, gin.H{"error": fmt.Sprintf("Role %s required", role)})
			c.Abort()
			return
		}

		c.Next()
	}
}

// GetCurrentUser context'ten current user'ı alır
func GetCurrentUser(c *gin.Context) (*UserInfo, error) {
	userValue, exists := c.Get("user")
	if !exists {
		return nil, fmt.Errorf("user not found in context")
	}

	user, ok := userValue.(*UserInfo)
	if !ok {
		return nil, fmt.Errorf("invalid user data")
	}

	return user, nil
}
