package routes

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/aflahahamed/ecommerce/controllers"
	"github.com/aflahahamed/ecommerce/tokens"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestRouteAuthentication(t *testing.T) {
	t.Setenv("SECRET_KEY", "test-secret")
	router := gin.New()
	UserRoutes(router, controllers.NewApplication(nil, nil))
	request := func(method, path, header string) int {
		r := httptest.NewRequest(method, path, strings.NewReader("{}"))
		r.Header.Set("Authorization", header)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		return w.Code
	}
	for _, route := range router.Routes() {
		want := 401
		if route.Path == "/users/login" || route.Path == "/users/signup" {
			want = 400
		}
		if got := request(route.Method, route.Path, ""); got != want {
			t.Errorf("%s returned %d, want %d", route.Path, got, want)
		}
	}
	id := primitive.NewObjectID()
	access, err := tokens.Generate(id)
	if err != nil {
		t.Fatal(err)
	}
	if got := request("GET", "/users/search", "Bearer "+access); got != 400 {
		t.Fatalf("search returned %d", got)
	}
	if got := request("POST", "/admin/addproduct", "Bearer "+access); got != 403 {
		t.Fatalf("non-admin returned %d", got)
	}
	t.Setenv("ADMIN_USER_ID", id.Hex())
	if got := request("POST", "/admin/addproduct", "Bearer "+access); got != 400 {
		t.Fatalf("admin returned %d", got)
	}

	future := jwt.NewNumericDate(time.Now().Add(time.Hour))
	for _, test := range []struct {
		method jwt.SigningMethod
		claims jwt.RegisteredClaims
		key    string
	}{
		{jwt.SigningMethodHS256, jwt.RegisteredClaims{Subject: id.Hex(), ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour))}, "test-secret"},
		{jwt.SigningMethodHS256, jwt.RegisteredClaims{Subject: id.Hex()}, "test-secret"},
		{jwt.SigningMethodHS256, jwt.RegisteredClaims{Subject: "bad", ExpiresAt: future}, "test-secret"},
		{jwt.SigningMethodHS384, jwt.RegisteredClaims{Subject: id.Hex(), ExpiresAt: future}, "test-secret"},
		{jwt.SigningMethodHS256, jwt.RegisteredClaims{Subject: id.Hex(), ExpiresAt: future}, "other-secret"},
	} {
		raw, err := jwt.NewWithClaims(test.method, test.claims).SignedString([]byte(test.key))
		if err != nil {
			t.Fatal(err)
		}
		if got := request("GET", "/users/search", "Bearer "+raw); got != 401 {
			t.Errorf("invalid token returned %d", got)
		}
	}
}
