package middleware

import (
	"errors"
	"net/http"
	"os"
	"strings"

	"ctfOffShore/database"
	"ctfOffShore/entity"

	"github.com/golang-jwt/jwt/v4"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func SubadminDeletedMiddleware(db *database.DB, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Authorization header is required", http.StatusUnauthorized)
			return
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenStr == authHeader {
			http.Error(w, "Bearer token is required", http.StatusUnauthorized)
			return
		}

		token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, errors.New("unexpected signing method")
			}
			return []byte(os.Getenv("JWT_SECRET_KEY")), nil
		})
		if err != nil || !token.Valid {
			http.Error(w, "Invalid token", http.StatusUnauthorized)
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok || !token.Valid {
			http.Error(w, "Failed to parse token claims", http.StatusUnauthorized)
			return
		}

		aId, ok := claims["Id"].(string)
		if !ok {
			http.Error(w, "Invalid admin ID in token claims", http.StatusUnauthorized)
			return
		}

		adminId, err := primitive.ObjectIDFromHex(aId)
		if err != nil {
			http.Error(w, "Invalid admin ID", http.StatusUnauthorized)
			return
		}

		role, ok := claims["role"].(string)
		if !ok {
			http.Error(w, "Role not found in token claims", http.StatusUnauthorized)
			return
		}

		if strings.ToLower(role) == "admin" {
			adminDoc := entity.AdminEntity{}
			filter := bson.M{"_id": adminId}
			err = db.GetCollection("admin").FindOne(r.Context(), filter).Decode(&adminDoc)
			if err != nil {
				if err == mongo.ErrNoDocuments {
					http.Error(w, "No admin found", http.StatusNotFound)
					return
				}
				http.Error(w, "Error getting admin", http.StatusInternalServerError)
				return
			}

			if adminDoc.IsDeleted {
				http.Error(w, "The sub-admin account is deleted. You cannot proceed.", http.StatusForbidden)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
