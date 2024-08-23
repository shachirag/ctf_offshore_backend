package utils

import "go.mongodb.org/mongo-driver/bson/primitive"

func Contains(slice []primitive.ObjectID, item primitive.ObjectID) bool {
	for _, v := range slice {
		if v == item {
			return true
		}
	}
	return false
}
