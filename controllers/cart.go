package controllers

import (
	"errors"
	"net/http"

	"github.com/aflahahamed/ecommerce/database"
	"github.com/aflahahamed/ecommerce/middleware"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func (app *Application) AddToCart() gin.HandlerFunc {
	return app.productAction(database.AddProductToCart)
}

func (app *Application) RemoveItem() gin.HandlerFunc {
	return app.productAction(database.RemoveCartItem)
}

func (app *Application) InstantBuy() gin.HandlerFunc {
	return app.productAction(database.InstantBuy)
}

func (app *Application) productAction(action database.ProductAction) gin.HandlerFunc {
	return func(c *gin.Context) {
		product, err := primitive.ObjectIDFromHex(c.Query("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product ID"})
			return
		}
		ctx, cancel := requestContext(c)
		defer cancel()
		respondToCart(c, action(ctx, app.ProdCollection, app.UserCollection, product, middleware.UserID(c)))
	}
}

func (app *Application) BuyFromCart() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := requestContext(c)
		defer cancel()
		respondToCart(c, database.BuyItemFromCart(ctx, app.UserCollection, middleware.UserID(c)))
	}
}

func respondToCart(c *gin.Context, err error) {
	switch {
	case errors.Is(err, mongo.ErrNoDocuments):
		c.JSON(http.StatusNotFound, gin.H{"error": "product or account not found"})
	case errors.Is(err, database.ErrEmptyCart):
		c.JSON(http.StatusConflict, gin.H{"error": "cart is empty"})
	case err != nil:
		c.AbortWithStatus(http.StatusInternalServerError)
	default:
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	}
}
