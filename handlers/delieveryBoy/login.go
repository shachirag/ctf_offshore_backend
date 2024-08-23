package delieveryboy

import (
	"context"
	"ctfOffShore/database"
	"ctfOffShore/entity"
	"ctfOffShore/graph/model"
	"os"
	"strings"
	"time"

	jtoken "github.com/golang-jwt/jwt/v4"
	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

func LoginTracker(ctx context.Context, db *database.DB, input model.TrackerLoginRequestInput) (*model.TrackInfoPersonLoginResponse, error) {
	var (
		buyerColl = db.GetCollection("buyer")
		adminColl = db.GetCollection("admin")
		buyer     entity.BuyerEntity
		admin     entity.AdminEntity
		role      string
	)

	smallEmail := strings.ToLower(input.Email)

	buyerFilter := bson.M{"personalInfo.email": smallEmail}

	err := buyerColl.FindOne(ctx, buyerFilter).Decode(&buyer)
	if err == mongo.ErrNoDocuments {
		adminFilter := bson.M{"email": smallEmail, "isDeleted": false}
		err = adminColl.FindOne(ctx, adminFilter).Decode(&admin)
		if err == mongo.ErrNoDocuments {
			return nil, gqlerror.Errorf("invalid credentials")
		} else if err != nil {
			return nil, gqlerror.Errorf("Internal server error, while getting the admin: " + err.Error())
		}
		role = admin.Role
	} else if err != nil {
		return nil, gqlerror.Errorf("Internal server error, while getting the user: " + err.Error())
	} else {
		role = "buyer"
	}

	var password string
	if role == "buyer" {
		password = buyer.PersonalInfo.Password
	} else {
		password = admin.Password
		if admin.IsDeleted {
			return nil, gqlerror.Errorf("Your Accounted Deleted By Administrator")
		}
	}

	err = bcrypt.CompareHashAndPassword([]byte(password), []byte(strings.TrimSpace(input.Password)))
	if err != nil {
		return nil, gqlerror.Errorf("Invalid credentials")
	}

	_secret := os.Getenv("JWT_SECRET_KEY")
	month := (time.Hour * 24) * 30
	var claims jtoken.MapClaims
	if role == "buyer" {
		claims = jtoken.MapClaims{
			"Id":    buyer.Id,
			"email": buyer.PersonalInfo.Email,
			"role":  role,
			"exp":   time.Now().Add(month * 6).Unix(),
		}
	} else {
		claims = jtoken.MapClaims{
			"Id":    admin.Id,
			"email": admin.Email,
			"role":  role,
			"exp":   time.Now().Add(month * 6).Unix(),
		}
	}

	token := jtoken.NewWithClaims(jtoken.SigningMethodHS256, claims)
	_token, err := token.SignedString([]byte(_secret))
	if err != nil {
		return nil, gqlerror.Errorf("Token is not valid: " + err.Error())
	}

	if role == "buyer" {
		return &model.TrackInfoPersonLoginResponse{
			ID:        buyer.Id.Hex(),
			FirstName: buyer.PersonalInfo.Name,
			Email:     buyer.PersonalInfo.Email,
			Image:     buyer.PersonalInfo.Image,
			Role:      "buyer",
			Token:     _token,
		}, nil
	} else {
		return &model.TrackInfoPersonLoginResponse{
			ID:        admin.Id.Hex(),
			FirstName: admin.FirstName,
			LastName:  admin.LastName,
			Email:     admin.Email,
			Image:     admin.Image,
			Role:      admin.Role,
			Token:     _token,
		}, nil
	}
}
