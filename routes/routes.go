package routes

import (
	"github.com/aflahahamed/ecommerce/controllers"
	"github.com/aflahahamed/ecommerce/middleware"
	"github.com/gin-gonic/gin"
)

func UserRoutes(incomingRoutes *gin.Engine, app *controllers.Application) {
	incomingRoutes.POST("/users/signup", app.SignUp())
	incomingRoutes.POST("/users/login", app.Login())
	protected := incomingRoutes.Group("/", middleware.Authentication())
	protected.POST("/admin/addproduct", middleware.RequireAdmin, app.ProductViewerAdmin())
	protected.GET("/users/productview", app.SearchProduct())
	protected.GET("/users/search", app.SearchProductByQuery())
	protected.GET("/addtocart", app.AddToCart())
	protected.GET("/removeitem", app.RemoveItem())
	protected.POST("/addaddress", app.AddAddress())
	protected.PUT("/edithomeaddress", app.EditHomeAddress())
	protected.PUT("/editworkaddress", app.EditWorkAddress())
	protected.GET("/deleteaddresses", app.DeleteAddress())
	protected.GET("/cartcheckout", app.BuyFromCart())
	protected.GET("/instantbuy", app.InstantBuy())
}
