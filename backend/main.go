package main

import (
	"context"
	"fmt"
	"log"
	"net"

	pb "notifications/proto"

	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedNotificationServiceServer
}

// TODO get from DB

var generalNotifications = []*pb.Notification{
	{Id: 1, Title: "System maintenance scheduled", Read: false, Date: "2025-10-26"},
	{Id: 2, Title: "Your account was updated", Read: true, Date: "2025-10-25"},
}

var orderNotifications = []*pb.Notification{
	{Id: 10, Title: "Order #1234 placed successfully", Read: false, Date: "2025-10-26"},
	{Id: 11, Title: "Order #1233 shipped", Read: true, Date: "2025-10-25"},
}

var wishlistNotifications = []*pb.Notification{
	{Id: 20, Title: "Your wishlist item 'Eco Mug' is now available", Read: false, Date: "2025-10-27"},
}

var reportNotifications = []*pb.Notification{
	{Id: 30, Title: "New abuse report from user #882", Read: false, Date: "2025-10-26"},
}

var sellerNotifications = []*pb.Notification{
	{Id: 40, Title: "Seller 'NatureCo' added new product 'Organic Tea'", Read: false, Date: "2025-10-28"},
}

var emailNotifications = []*pb.Notification{
	{Id: 50, Title: "New promotion: 20% off Fair Trade items", Read: false, Date: "2025-10-28"},
}

var messageNotifications = []*pb.Notification{
	{Id: 60, Title: "You have a new message from Seller 'EcoCrafts'", Read: false, Date: "2025-10-27"},
}

// TODO: All handlers are mocked, request from other services or jumpseller

// Generic notifications
func (s *server) GetNotifications(ctx context.Context, _ *pb.Empty) (*pb.NotificationList, error) {
	fmt.Println("GetNotifications called")
	return &pb.NotificationList{Notifications: generalNotifications}, nil
}

// Mark as read
func (s *server) MarkAsRead(ctx context.Context, req *pb.NotificationId) (*pb.Notification, error) {
	fmt.Println("MarkAsRead called")
	all := [][]*pb.Notification{
		generalNotifications,
		orderNotifications,
		wishlistNotifications,
		reportNotifications,
		sellerNotifications,
		emailNotifications,
		messageNotifications,
	}

	for _, group := range all {
		for _, n := range group {
			if n.Id == req.Id {
				n.Read = true
				fmt.Println("Marked as read:", n.Title)
				return n, nil
			}
		}
	}
	return nil, fmt.Errorf("notification %d not found", req.Id)
}

// Order notifications
func (s *server) GetOrderNotifications(ctx context.Context, _ *pb.Empty) (*pb.NotificationList, error) {
	fmt.Println("GetOrderNotifications called")
	return &pb.NotificationList{Notifications: orderNotifications}, nil
}

// Wishlist notifications
func (s *server) GetWishlistNotifications(ctx context.Context, _ *pb.Empty) (*pb.NotificationList, error) {
	fmt.Println("GetWishlistNotifications called")
	return &pb.NotificationList{Notifications: wishlistNotifications}, nil
}

// Report notifications
func (s *server) GetReportNotifications(ctx context.Context, _ *pb.Empty) (*pb.NotificationList, error) {
	fmt.Println("GetReportNotifications called")
	return &pb.NotificationList{Notifications: reportNotifications}, nil
}

// Seller notifications
func (s *server) GetSellerNotifications(ctx context.Context, _ *pb.Empty) (*pb.NotificationList, error) {
	fmt.Println("GetSellerNotifications called")
	return &pb.NotificationList{Notifications: sellerNotifications}, nil
}

// Email notifications
func (s *server) GetEmailNotifications(ctx context.Context, _ *pb.Empty) (*pb.NotificationList, error) {
	fmt.Println("GetEmailNotifications called")
	return &pb.NotificationList{Notifications: emailNotifications}, nil
}

// Message notifications
func (s *server) GetMessageNotifications(ctx context.Context, _ *pb.Empty) (*pb.NotificationList, error) {
	fmt.Println("GetMessageNotifications called")
	return &pb.NotificationList{Notifications: messageNotifications}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":8081")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterNotificationServiceServer(s, &server{})
	fmt.Println("Backend running on gRPC :8081")

	if err := s.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
