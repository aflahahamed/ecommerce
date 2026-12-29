package controllers

import (
	"github.com/aflahahamed/ecommerce/middleware"
	"github.com/aflahahamed/ecommerce/models"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"net/http"
)

func (app *Application) AddAddress() gin.HandlerFunc {
	return func(c *gin.Context) {
		var address models.Address
		if !bind(c, &address) {
			return
		}
		address.Address_ID = primitive.NewObjectID()
		filter := bson.M{"_id": middleware.UserID(c), "address.1": bson.M{"$exists": false}}
		app.updateAddress(c, filter, bson.M{"$push": bson.M{"address": address}})
	}
}

func (app *Application) EditHomeAddress() gin.HandlerFunc { return app.editAddress("address.0") }
func (app *Application) EditWorkAddress() gin.HandlerFunc { return app.editAddress("address.1") }

func (app *Application) editAddress(path string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var address models.Address
		if !bind(c, &address) {
			return
		}
		filter := bson.M{"_id": middleware.UserID(c), path: bson.M{"$exists": true}}
		fields := bson.M{path + ".house_name": address.House, path + ".street_name": address.Street, path + ".city_name": address.City, path + ".pin_code": address.Pincode}
		app.updateAddress(c, filter, bson.M{"$set": fields})
	}
}

func (app *Application) DeleteAddress() gin.HandlerFunc {
	return func(c *gin.Context) {
		app.updateAddress(c, bson.M{"_id": middleware.UserID(c)}, bson.M{"$set": bson.M{"address": []models.Address{}}})
	}
}

func (app *Application) updateAddress(c *gin.Context, filter, update bson.M) {
	ctx, cancel := requestContext(c)
	defer cancel()
	result, err := app.UserCollection.UpdateOne(ctx, filter, update)
	if err != nil {
		c.AbortWithStatus(500)
		return
	}
	if result.MatchedCount == 0 {
		c.JSON(http.StatusConflict, gin.H{"error": "address slot unavailable"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "addresses updated"})
}
