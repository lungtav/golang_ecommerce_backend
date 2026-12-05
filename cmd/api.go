package main

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/lungtav/golang_ecommerce_backend/internals/auth"
	"github.com/lungtav/golang_ecommerce_backend/internals/carts"
	"github.com/lungtav/golang_ecommerce_backend/internals/categories"
	"github.com/lungtav/golang_ecommerce_backend/internals/db"
	"github.com/lungtav/golang_ecommerce_backend/internals/orders"
	"github.com/lungtav/golang_ecommerce_backend/internals/payments"
	"github.com/lungtav/golang_ecommerce_backend/internals/platform/mailer"
	mw "github.com/lungtav/golang_ecommerce_backend/internals/platform/middleware"
	"github.com/lungtav/golang_ecommerce_backend/internals/platform/response"
	"github.com/lungtav/golang_ecommerce_backend/internals/products"
	"github.com/lungtav/golang_ecommerce_backend/internals/stores"
)

// mount wires the HTTP router. Route groups that only read public data stay
// open; everything that mutates data sits behind JWT authentication.
func (app *application) mount() http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(mw.RequestLogger(slog.Default()))
	r.Use(middleware.Recoverer)
	r.Use(mw.SecurityHeaders)
	r.Use(mw.CORS(app.config.corsAllowedOrigins))

	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		response.Error(w, http.StatusNotFound, "route not found")
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		response.Error(w, http.StatusMethodNotAllowed, "method not allowed")
	})

	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		response.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	r.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		if err := app.db.Ping(ctx); err != nil {
			slog.Error("readiness check failed", "error", err)
			response.Error(w, http.StatusServiceUnavailable, "database unavailable")
			return
		}

		response.JSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})

	queries := db.New(app.db)
	mailer := mailer.New(app.config.resendApiKey)
	jwtSecret := app.config.jwtSecretKey
	frontendUrl := app.config.frontendUrl
	pool := app.db
	paystack := app.paystack

	//auth
	authService := auth.NewService(queries, mailer, jwtSecret, frontendUrl, pool)
	authHandler := auth.NewHandler(authService)

	r.Route("/auth", func(r chi.Router) {
		r.Post("/sign-up", authHandler.SignUp)
		r.Post("/sign-in", authHandler.SignIn)
		r.Post("/resend-verification", authHandler.ResendVerification)
		r.Post("/verify-email", authHandler.VerifyEmail)
		r.Post("/refresh", authHandler.Refresh)
		r.Post("/logout", authHandler.Logout)
	})

	//stores
	storesService := stores.NewService(queries)
	storesHandler := stores.NewHandler(storesService)
	r.Route("/stores", func(r chi.Router) {
		// Public storefront reads.
		r.Get("/{storeId}", storesHandler.GetStore)
		r.Get("/{storeId}/products", storesHandler.GetProductsByStore)

		// Owner-only writes.
		r.Group(func(r chi.Router) {
			r.Use(mw.Auth(jwtSecret))
			r.Post("/", storesHandler.CreateStore)
			r.Put("/{storeId}", storesHandler.UpdateStore)
		})
	})

	//products
	productsService := products.NewService(queries, pool)
	productsHandler := products.NewHandler(productsService)
	r.Route("/products", func(r chi.Router) {
		r.Get("/{productId}", productsHandler.GetProduct)

		r.Group(func(r chi.Router) {
			r.Use(mw.Auth(jwtSecret))
			r.Post("/", productsHandler.CreateProduct)
		})
	})

	//categories
	categoriesService := categories.NewService(queries)
	categoriesHandler := categories.NewHandler(categoriesService)
	r.Route("/categories", func(r chi.Router) {
		r.Get("/", categoriesHandler.ListCategories)

		r.Group(func(r chi.Router) {
			r.Use(mw.Auth(jwtSecret))
			r.Post("/", categoriesHandler.CreateCategory)
		})
	})

	//carts
	cartsService := carts.NewService(queries, pool)
	cartsHandler := carts.NewHandler(cartsService)
	r.Route("/carts", func(r chi.Router) {
		r.Use(mw.Auth(jwtSecret))
		r.Get("/", cartsHandler.GetCartItems)
		r.Post("/", cartsHandler.AddToCart)
		r.Patch("/{productVariantId}", cartsHandler.UpdateCartItem)
		r.Delete("/{productVariantId}", cartsHandler.RemoveCartItem)
	})

	//payments
	paymentsService := payments.NewService(queries, paystack, pool)
	paymentsHandler := payments.NewHandler(paymentsService, app.config.paystackSecretKey)

	// webhook is authenticated by Paystack's HMAC signature, not a JWT,
	// so it must live outside the authenticated route group.
	r.Post("/payments/webhook", paymentsHandler.Webhook)

	//orders
	ordersService := orders.NewService(queries, pool)
	ordersHandler := orders.NewHandler(ordersService)
	r.Route("/orders", func(r chi.Router) {
		r.Use(mw.Auth(jwtSecret))
		r.Get("/", ordersHandler.ListOrders)
		r.Post("/", ordersHandler.CreateOrder)
		r.Get("/{orderId}", ordersHandler.GetOrder)
		r.Post("/{orderId}/pay", paymentsHandler.PayOrder)
	})

	return r
}
