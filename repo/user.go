package repository

import (
	"context"

	"go_fiber_api/model"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type UserRepository interface {
	FindByUsername(ctx context.Context, sername string) (*model.User, error)
	FindByUserID(ctx context.Context, userID string) (*model.User, error)
	Create(ctx context.Context, user *model.User) error
}

type userRepository struct {
	Collection *mongo.Collection
}

func NewUserRepository(collection *mongo.Collection) UserRepository {
	return &userRepository{
		Collection: collection,
	}
}

func (r *userRepository) FindByUsername(ctx context.Context, username string) (*model.User, error) {
	var user model.User
	err := r.Collection.FindOne(ctx, bson.M{"username": username}).Decode(&user)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *userRepository) Create(ctx context.Context, user *model.User) error {
	_, err := r.Collection.InsertOne(ctx, user)
	return err
}

func (r *userRepository) FindByUserID(ctx context.Context, id string) (*model.User, error) {
	var user model.User
	err := r.Collection.FindOne(ctx, bson.M{"_id": id}).Decode(&user)
	if err != nil {
		return nil, err
	}

	return &user, nil
}
