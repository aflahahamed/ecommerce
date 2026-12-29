package database

import (
	"context"
	"errors"
	"time"

	"github.com/aflahahamed/ecommerce/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

var ErrEmptyCart = errors.New("cart is empty")

type ProductAction func(context.Context, *mongo.Collection, *mongo.Collection, primitive.ObjectID, primitive.ObjectID) error

func updateUser(ctx context.Context, users *mongo.Collection, id primitive.ObjectID, update any) error {
	result, err := users.UpdateOne(ctx, bson.M{"_id": id}, update)
	if err == nil && result.MatchedCount == 0 {
		return mongo.ErrNoDocuments
	}
	return err
}

func AddProductToCart(ctx context.Context, products, users *mongo.Collection, productID, userID primitive.ObjectID) error {
	var item models.ProductUser
	if err := products.FindOne(ctx, bson.M{"_id": productID}).Decode(&item); err != nil {
		return err
	}
	return updateUser(ctx, users, userID, bson.M{"$push": bson.M{"usercart": item}})
}

// Earlier carts wrapped the product in a literal "$set" field.
func cartProduct() bson.M {
	legacy := bson.M{"$getField": bson.M{"field": bson.M{"$literal": "$set"}, "input": "$$item"}}
	return bson.M{"$ifNull": bson.A{legacy, "$$item"}}
}

func RemoveCartItem(ctx context.Context, _ *mongo.Collection, users *mongo.Collection, productID, userID primitive.ObjectID) error {
	itemID := bson.M{"$getField": bson.M{"field": "_id", "input": cartProduct()}}
	keep := bson.M{"$filter": bson.M{
		"input": "$usercart",
		"as":    "item",
		"cond":  bson.M{"$ne": bson.A{itemID, productID}},
	}}
	return updateUser(ctx, users, userID, mongo.Pipeline{{{Key: "$set", Value: bson.M{"usercart": keep}}}})
}

func BuyItemFromCart(ctx context.Context, users *mongo.Collection, userID primitive.ObjectID) error {
	// Resolve legacy entries and calculate the total from the same cart snapshot.
	items := bson.M{"$map": bson.M{"input": "$usercart", "as": "item", "in": cartProduct()}}
	prices := bson.M{"$map": bson.M{"input": items, "in": "$$this.price"}}
	order := bson.M{
		"_id":            primitive.NewObjectID(),
		"ordered_at":     time.Now(),
		"payment_method": models.Payment{COD: true},
		"discount":       0,
		"order_list":     items,
		"total_price":    bson.M{"$sum": prices},
	}
	update := mongo.Pipeline{{{Key: "$set", Value: bson.M{
		"orders":   bson.M{"$concatArrays": bson.A{bson.M{"$ifNull": bson.A{"$orders", bson.A{}}}, bson.A{order}}},
		"usercart": bson.A{},
	}}}}
	result, err := users.UpdateOne(ctx, bson.M{"_id": userID, "usercart.0": bson.M{"$exists": true}}, update)
	if err == nil && result.MatchedCount == 0 {
		return ErrEmptyCart
	}
	return err
}

func InstantBuy(ctx context.Context, products, users *mongo.Collection, productID, userID primitive.ObjectID) error {
	var item models.ProductUser
	if err := products.FindOne(ctx, bson.M{"_id": productID}).Decode(&item); err != nil {
		return err
	}
	order := models.Order{
		Order_ID:       primitive.NewObjectID(),
		Ordered_At:     time.Now(),
		Order_Cart:     []models.ProductUser{item},
		Price:          item.Price,
		Payment_Method: models.Payment{COD: true},
	}
	return updateUser(ctx, users, userID, bson.M{"$push": bson.M{"orders": order}})
}
