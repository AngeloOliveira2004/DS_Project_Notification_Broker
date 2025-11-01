package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	pb "notifications/proto"

	"google.golang.org/grpc"
)

var grpcClient pb.NotificationServiceClient

func withCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, PATCH, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

// Handlers

// Orders and product sold
func handleOrderNotifications(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Received request for order notifications")

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	res, err := grpcClient.GetOrderNotifications(ctx, &pb.Empty{})
	if err != nil {
		http.Error(w, "Failed to fetch order notifications", 500)
		return
	}

	writeJSON(w, res.Notifications)
}

// Wishlist item available
func handleWishlistNotifications(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Received request for wishlist notifications")

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	res, err := grpcClient.GetWishlistNotifications(ctx, &pb.Empty{})
	if err != nil {
		http.Error(w, "Failed to fetch wishlist notifications", 500)
		return
	}

	writeJSON(w, res.Notifications)
}

// Reports (admin notifications)
func handleReportNotifications(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Received request for report notifications")

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	res, err := grpcClient.GetReportNotifications(ctx, &pb.Empty{})
	if err != nil {
		http.Error(w, "Failed to fetch report notifications", 500)
		return
	}

	writeJSON(w, res.Notifications)
}

// Subscribed seller adds new product
func handleSellerNotifications(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Received request for seller notifications")

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	res, err := grpcClient.GetSellerNotifications(ctx, &pb.Empty{})
	if err != nil {
		http.Error(w, "Failed to fetch seller notifications", 500)
		return
	}

	writeJSON(w, res.Notifications)
}

// Email updates (promotions, news, etc.)
func handleEmailNotifications(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Received request for email notifications")

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	res, err := grpcClient.GetEmailNotifications(ctx, &pb.Empty{})
	if err != nil {
		http.Error(w, "Failed to fetch email notifications", 500)
		return
	}

	writeJSON(w, res.Notifications)
}

// New user messages
func handleMessageNotifications(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Received request for message notifications")

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	res, err := grpcClient.GetMessageNotifications(ctx, &pb.Empty{})
	if err != nil {
		http.Error(w, "Failed to fetch message notifications", 500)
		return
	}

	writeJSON(w, res.Notifications)
}

// PATCH /api/notifications/:id/read
func handleMarkAsRead(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Mark as read")
	// Needs to be patch
	if r.Method != http.MethodPatch {
		http.NotFound(w, r)
		fmt.Println("1")
		return
	}

	// Expect URL of the form /api/notifications/<id>/read
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	fmt.Println(parts)
	if len(parts) != 4 || parts[0] != "api" || parts[1] != "notifications" || parts[3] != "read" {
		http.NotFound(w, r)
		fmt.Println("2")
		return
	}

	idStr := parts[2]
	idInt, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid notification ID", http.StatusBadRequest)
		return
	}

	id := int32(idInt) // cast to int32

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	res, err := grpcClient.MarkAsRead(ctx, &pb.NotificationId{Id: id})
	if err != nil {
		http.Error(w, "Failed to mark notification as read", http.StatusInternalServerError)
		fmt.Println("4")
		return
	}

	writeJSON(w, res)
}
func handleGetAllNotifications(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Fetching all notifications (aggregated)")

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	// Call backend for each type of notification (mocked RPC)
	allNotifications := []*pb.Notification{}

	if res, err := grpcClient.GetNotifications(ctx, &pb.Empty{}); err == nil {
		allNotifications = append(allNotifications, res.Notifications...)
	}

	if res, err := grpcClient.GetOrderNotifications(ctx, &pb.Empty{}); err == nil {
		allNotifications = append(allNotifications, res.Notifications...)
	}

	if res, err := grpcClient.GetWishlistNotifications(ctx, &pb.Empty{}); err == nil {
		allNotifications = append(allNotifications, res.Notifications...)
	}

	if res, err := grpcClient.GetReportNotifications(ctx, &pb.Empty{}); err == nil {
		allNotifications = append(allNotifications, res.Notifications...)
	}

	if res, err := grpcClient.GetSellerNotifications(ctx, &pb.Empty{}); err == nil {
		allNotifications = append(allNotifications, res.Notifications...)
	}

	if res, err := grpcClient.GetEmailNotifications(ctx, &pb.Empty{}); err == nil {
		allNotifications = append(allNotifications, res.Notifications...)
	}

	if res, err := grpcClient.GetMessageNotifications(ctx, &pb.Empty{}); err == nil {
		allNotifications = append(allNotifications, res.Notifications...)
	}

	writeJSON(w, allNotifications)
}

func main() {
	// Read backend URL from environment variable (full URL)
	backendURL := os.Getenv("BACKEND_URL")
	if backendURL == "" {
		backendHost := os.Getenv("BACKEND_HOST")
		if backendHost == "" {
			backendHost = "localhost"
		}
		backendPort := os.Getenv("BACKEND_PORT")
		if backendPort == "" {
			backendPort = "8081"
		}
		backendURL = fmt.Sprintf("%s:%s", backendHost, backendPort)
	}

	// Connect to backend gRPC server
	conn, err := grpc.Dial(backendURL, grpc.WithInsecure())
	if err != nil {
		log.Fatalf("could not connect to backend at %s: %v", backendURL, err)
	}
	defer conn.Close()

	grpcClient = pb.NewNotificationServiceClient(conn)

	// REST endpoints
	http.HandleFunc("/api/notifications/all", withCORS(handleGetAllNotifications))
	http.HandleFunc("/api/orders", withCORS(handleOrderNotifications))
	http.HandleFunc("/api/wishlist", withCORS(handleWishlistNotifications))
	http.HandleFunc("/api/reports", withCORS(handleReportNotifications))
	http.HandleFunc("/api/subscriptions", withCORS(handleSellerNotifications))
	http.HandleFunc("/api/emails", withCORS(handleEmailNotifications))
	http.HandleFunc("/api/messages", withCORS(handleMessageNotifications))
	http.HandleFunc("/api/notifications/", withCORS(handleMarkAsRead))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // Cloud Run default
	}

	fmt.Printf("🚀 Middleware running on :%s (REST) → backend %s (gRPC)\n", port, backendURL)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
