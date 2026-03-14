package models

import "go.mongodb.org/mongo-driver/v2/bson"

type User struct {
	// omit bỏ qua
	// empty rỗng
	ID    bson.ObjectID `bson:"_id,omitempty"`
	Name  string        `bson:"name"`
	Email string        `bson:"email"`
}
