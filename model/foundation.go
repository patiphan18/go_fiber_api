package model

import "go.mongodb.org/mongo-driver/bson/primitive"

func GenerateNewID() string {
	return primitive.NewObjectID().Hex()
}
