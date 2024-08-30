package main

import (
	"log"
	"net/http"
	"os"

	"ctfOffShore/app"
	"ctfOffShore/database"
	graph "ctfOffShore/graph/resolvers"
	"ctfOffShore/middleware"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/gorilla/handlers"
)

const defaultPort = "8080"

func main() {
	err := app.SetupAndRunApp()
	if err != nil {
		panic(err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	db := database.Connect()
	s3 := database.GetS3Uploader()
	ses := database.GetSesClient()
	resolver := &graph.Resolver{
		DB:        db,
		S3Client:  s3,
		SESClient: ses,
	}

	srv := handler.NewDefaultServer(graph.NewExecutableSchema(graph.Config{Resolvers: resolver}))

	srv.AddTransport(&transport.POST{})
	srv.AddTransport(&transport.Options{})

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message": "success"}`))
	})

	router := http.NewServeMux()

	router.Handle("/query", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		opName := r.Header.Get("X-GraphQL-Operation-Name")
		if opName == "" {
			http.Error(w, "Operation name header is required", http.StatusBadRequest)
			return
		}

		authRequiredOperations := mergeOperations(
			getSellerOperations(),
			getAdminOperations(),
			getBuyerOperations(),
			getTrackerOperations(),
			getConsumerOperations(),
		)

		if authRequiredOperations[opName] {
			jwtValidatedHandler := middleware.ValidateJWT(srv)
			handler := middleware.SubadminDeletedMiddleware(db, jwtValidatedHandler)
			handler.ServeHTTP(w, r)
		} else {
			srv.ServeHTTP(w, r)
		}
	}))

	router.Handle("/schema", srv)

	router.Handle("/", playground.Handler("GraphQL Playground", "/query"))

	corsMiddleware := handlers.CORS(
		handlers.AllowedOrigins([]string{"*"}),
		handlers.AllowedMethods([]string{"GET", "POST", "OPTIONS", "PUT", "DELETE"}),
		handlers.AllowedHeaders([]string{"Authorization", "Content-Type", "X-GraphQL-Operation-Name"}),
	)

	log.Printf("connect to http://localhost:%s/ for GraphQL Playground", port)
	log.Fatal(http.ListenAndServe(":"+port, corsMiddleware(router)))
}

func mergeOperations(maps ...map[string]bool) map[string]bool {
	result := make(map[string]bool)
	for _, m := range maps {
		for k, v := range m {
			result[k] = v
		}
	}
	return result
}

func getSellerOperations() map[string]bool {
	return map[string]bool{
		"SellerSignup":                    false,
		"SellerVerifyOtpForSignup":        false,
		"SellerForgotPassword":            false,
		"SellerVerifyOtpForResetPassword": false,
		"SellerResetPassword":             false,
		"LoginSeller":                     false,
		"SellerChangePassword":            true,
		"EditSeller":                      true,
		"GetSellerData":                   true,
		"GetSellerEarnings":               true,
		"GetTotalEarningsMobile":          true,
		"FetchApprovalStatus":             true,
		"AddCatch":                        true,
		"GetCatch":                        true,
		"EditCatch":                       true,
		"DeleteCatch":                     true,
		"GetFishes":                       true,
		"GetAllCatches":                   true,
		"DeleteSellerAccount":             true,
	}
}

func getAdminOperations() map[string]bool {
	return map[string]bool{
		"ForgotPassword":              false,
		"ResendOtp":                   false,
		"ResetPassword":               false,
		"VerifyOtpForResetPassword":   false,
		"LoginAdmin":                  false,
		"ChangePassword":              true,
		"EditAdmin":                   true,
		"GetAdminData":                true,
		"GetApprovedSellers":          true,
		"GetSellerCatches":            true,
		"ChangeStatus":                true,
		"GetPendingRequests":          true,
		"GetSellerRequestDetail":      true,
		"GetDashboardCounts":          true,
		"CatchChangeStatus":           true,
		"GetAdminCatches":             true,
		"GetCatchDetail":              true,
		"EditAdminSideCatch":          true,
		"EditAdminSideBuyerPrice":     true,
		"GetAdminBuyerDetail":         true,
		"GetAdminBuyers":              true,
		"AddFishInventory":            true,
		"EditFishInventory":           true,
		"HideUnhideFishInventoryData": true,
		"GetAllFishInventories":       true,
		"ExportFishInventories":       true,
		"GetCategoryData":             true,
		"GetCatchesByFish":            true,
		"AdminDeleteCatch":            true,
		"AdminCatchesTrackInfo":       true,
		"ChangePaymentStatus":         true,
		"GetAllOrders":                true,
		"GetAdminBuyerOrders":         true,
		"GetAdminBuyerOrderDetail":    true,
		"CompleteOrder":               true,
		"ExportOrders":                true,
		"AddSubadmin":                 true,
		"DeleteSubadmin":              true,
		"EditSubadmin":                true,
		"GetSubadmin":                 true,
		"GetSubadmins":                true,
	}
}

func getBuyerOperations() map[string]bool {
	return map[string]bool{
		"BuyerForgotPassword":            false,
		"LoginBuyer":                     false,
		"BuyerResetPassword":             false,
		"BuyerSignup":                    false,
		"BuyerVerifyOtpForResetPassword": false,
		"BuyerVerifyOtpForSignup":        false,
		"BuyerChangePassword":            true,
		"EditBuyer":                      true,
		"GetBuyerData":                   true,
		"GetBuyerFishCatches":            true,
		"GetBuyerFishInventories":        true,
		"GetBuyerFishCatchDetail":        true,
		"AddToCart":                      true,
		"DeletedCart":                    true,
		"GetCart":                        true,
		"AddOrder":                       true,
		"GetBuyerOrders":                 true,
		"BuyerOrderDetail":               true,
		"UsaStates":                      false,
	}
}

func getTrackerOperations() map[string]bool {
	return map[string]bool{
		"LoginTracker":                             false,
		"TrackInfoPersonForgotPassword":            false,
		"TrackInfoPersonVerifyOtpForResetPassword": false,
		"TrackInfoPersonResetPassword":             true,
		"TrackInfoPersonChangePassword":            true,
		"TrackInfoPersonDetail":                    true,
		"GetFishDetailbyTagNumber":                 true,
		"ScannedBy":                                true,
		"DeliveryStatus":                           true,
		"AddStatusNote":                            true,
		"TrackInfo":                                true,
	}
}

func getConsumerOperations() map[string]bool {
	return map[string]bool{
		"ConsumerLogin":                     false,
		"ConsumerSignup":                    false,
		"ConsumerVerifyOtpForSignup":        false,
		"ConsumerForgotPassword":            false,
		"ConsumerVerifyOtpForResetPassword": false,
		"ConsumerResetPassword":             false,
		"ConsumerDetail":                    true,
		"ConsumerEditProfile":               true,
		"ConsumerChangePassword":            true,
	}
}
