package controllers

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/aflahahamed/ecommerce/models"
	"github.com/aflahahamed/ecommerce/tokens"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"golang.org/x/crypto/bcrypt"
)

type Application struct {
	ProdCollection *mongo.Collection
	UserCollection *mongo.Collection
}

func NewApplication(products, users *mongo.Collection) *Application {
	return &Application{ProdCollection: products, UserCollection: users}
}

func (app *Application) EnsureIndexes() error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	for _, field := range []string{"email", "phone"} {
		_, err := app.UserCollection.Indexes().CreateOne(ctx, mongo.IndexModel{
			Keys: bson.D{{Key: field, Value: 1}}, Options: options.Index().SetUnique(true).SetSparse(true),
		})
		if err != nil {
			return err
		}
	}
	return nil
}

var validate = validator.New()

func bind(c *gin.Context, input any) bool {
	if c.ShouldBindJSON(input) != nil || validate.Struct(input) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return false
	}
	return true
}

func requestContext(c *gin.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(c.Request.Context(), 10*time.Second)
}

type credentials struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

func (app *Application) SignUp() gin.HandlerFunc {
	return func(c *gin.Context) {
		var input struct {
			credentials
			FirstName string `json:"first_name" validate:"required,min=2,max=30"`
			LastName  string `json:"last_name" validate:"required,min=2,max=30"`
			Phone     string `json:"phone" validate:"required"`
		}
		if !bind(c, &input) {
			return
		}
		if len(input.Password) < 6 || len(input.Password) > 72 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "password must be 6 to 72 bytes"})
			return
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
		if err != nil {
			c.AbortWithStatus(500)
			return
		}
		password := string(hash)
		id := primitive.NewObjectID()
		now := time.Now()
		user := models.User{
			ID: id, User_ID: id.Hex(),
			First_Name: &input.FirstName, Last_Name: &input.LastName,
			Phone: &input.Phone, Email: &input.Email, Password: &password,
			Created_At: now, Updated_At: now,
			UserCart:        []models.ProductUser{},
			Address_Details: []models.Address{},
			Order_Status:    []models.Order{},
		}
		ctx, cancel := requestContext(c)
		defer cancel()
		_, err = app.UserCollection.InsertOne(ctx, user)
		if mongo.IsDuplicateKeyError(err) {
			c.JSON(http.StatusConflict, gin.H{"error": "email or phone already registered"})
			return
		}
		if err != nil {
			c.AbortWithStatus(500)
			return
		}
		c.JSON(http.StatusCreated, gin.H{"user_id": id.Hex()})
	}
}

func (app *Application) Login() gin.HandlerFunc {
	return func(c *gin.Context) {
		var input credentials
		if !bind(c, &input) {
			return
		}
		ctx, cancel := requestContext(c)
		defer cancel()
		var user models.User
		err := app.UserCollection.FindOne(ctx, bson.M{"email": input.Email}, options.FindOne().SetProjection(bson.M{"password": 1})).Decode(&user)
		if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
			c.AbortWithStatus(500)
			return
		}
		if user.Password == nil || bcrypt.CompareHashAndPassword([]byte(*user.Password), []byte(input.Password)) != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
			return
		}
		access, err := tokens.Generate(user.ID)
		if err != nil {
			c.AbortWithStatus(500)
			return
		}
		c.Header("Cache-Control", "no-store")
		c.JSON(http.StatusOK, gin.H{"token": access, "user_id": user.ID.Hex()})
	}
}

func (app *Application) ProductViewerAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		var product models.Product
		if !bind(c, &product) {
			return
		}
		product.Product_ID = primitive.NewObjectID()
		ctx, cancel := requestContext(c)
		defer cancel()
		if _, err := app.ProdCollection.InsertOne(ctx, product); err != nil {
			c.AbortWithStatus(500)
			return
		}
		c.JSON(http.StatusCreated, product)
	}
}

func (app *Application) SearchProduct() gin.HandlerFunc {
	return func(c *gin.Context) { app.products(c, bson.M{}) }
}

func (app *Application) SearchProductByQuery() gin.HandlerFunc {
	return func(c *gin.Context) {
		name := strings.TrimSpace(c.Query("name"))
		if name == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "name is required"})
			return
		}
		app.products(c, bson.M{"product_name": primitive.Regex{Pattern: regexp.QuoteMeta(name), Options: "i"}})
	}
}

func (app *Application) products(c *gin.Context, filter bson.M) {
	ctx, cancel := requestContext(c)
	defer cancel()
	cursor, err := app.ProdCollection.Find(ctx, filter)
	if err != nil {
		c.AbortWithStatus(500)
		return
	}
	products := []models.Product{}
	if err = cursor.All(ctx, &products); err != nil {
		c.AbortWithStatus(500)
		return
	}
	c.JSON(http.StatusOK, products)
}
