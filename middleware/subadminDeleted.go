package middleware

import (
	"net/http"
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
		claims, ok := r.Context().Value(UserClaimsKey).(jwt.MapClaims)
		if !ok {
			http.Error(w, "Failed to parse token claims", http.StatusUnauthorized)
			return
		}

		uId := claims["Id"].(string)
		userId, err := primitive.ObjectIDFromHex(uId)
		if err != nil {
			http.Error(w, "Invalid admin ID", http.StatusUnauthorized)
			return
		}

		role := claims["role"].(string)
		if strings.ToLower(role) == "admin" {
			adminDoc := entity.AdminEntity{}
			filter := bson.M{"_id": userId}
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
