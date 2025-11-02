package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/smtp"
	"os"
	"time"

	pb "notifications/proto"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedNotificationServiceServer
}

var db *pgxpool.Pool

func sendMailTrapEmail(to, subject, body string) error {
	smtpHost := os.Getenv("MAILTRAP_HOST")
	smtpPort := os.Getenv("MAILTRAP_PORT")
	username := os.Getenv("MAILTRAP_USER")
	password := os.Getenv("MAILTRAP_PASS")

	auth := smtp.PlainAuth("", username, password, smtpHost)

	msg := []byte(fmt.Sprintf(
		"Subject: %s\r\n"+
			"From: %s\r\n"+
			"To: %s\r\n"+
			"\r\n%s\r\n",
		subject, "from@example.com", to, body,
	))

	addr := fmt.Sprintf("%s:%s", smtpHost, smtpPort)
	return smtp.SendMail(addr, auth, "from@example.com", []string{to}, msg)
}

func initDB() {
	/*dbURL := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
	)*/
	dbURL := "postgres://user:password@35.189.86.243:5432/notifications"

	var err error
	for i := 0; i < 10; i++ {
		db, err = pgxpool.New(context.Background(), dbURL)
		if err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if pingErr := db.Ping(ctx); pingErr == nil {
				fmt.Println("Connected to Postgres successfully")
				return
			}
		}
		fmt.Println("Waiting for database to be ready...")
		time.Sleep(3 * time.Second)
	}

	log.Fatalf("Unable to connect to database after retries: %v", err)
}

func getNotificationsByType(ctx context.Context, ntype string) ([]*pb.Notification, error) {
	fmt.Println(ntype)
	rows, err := db.Query(ctx, `
		SELECT id, title, read, date, user_id
		FROM notifications
		WHERE type = $1::notification_type
	`, ntype)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	notifications := []*pb.Notification{}
	for rows.Next() {
		var n pb.Notification
		var date time.Time
		var userID int32
		if err := rows.Scan(&n.Id, &n.Title, &n.Read, &date, &userID); err != nil {
			return nil, err
		}
		n.Date = date.Format("2006-01-02")
		n.UserId = userID
		notifications = append(notifications, &n)
	}
	return notifications, nil
}

func (s *server) GetNotifications(ctx context.Context, _ *pb.Empty) (*pb.NotificationList, error) {
	return &pb.NotificationList{Notifications: []*pb.Notification{}}, nil
}

func (s *server) GetOrderNotifications(ctx context.Context, _ *pb.Empty) (*pb.NotificationList, error) {
	n, err := getNotificationsByType(ctx, "new_order")
	if err != nil {
		return nil, err
	}
	return &pb.NotificationList{Notifications: n}, nil
}

func (s *server) GetWishlistNotifications(ctx context.Context, _ *pb.Empty) (*pb.NotificationList, error) {
	n, err := getNotificationsByType(ctx, "wishlist_available")
	if err != nil {
		return nil, err
	}
	return &pb.NotificationList{Notifications: n}, nil
}

var emailsSent = make(map[int32]bool) // Workaround to prevent multiple email (Just for testing)

func (s *server) GetReportNotifications(ctx context.Context, _ *pb.Empty) (*pb.NotificationList, error) {
	n, err := getNotificationsByType(ctx, "report")
	if err != nil {
		return nil, err
	}

	for _, notif := range n {
		if emailsSent[notif.Id] {
			continue
		}

		to := "recipient@example.com"
		subject := "New Report Notification"
		body := fmt.Sprintf("Report '%s' is available.", notif.Title)

		if err := sendMailTrapEmail(to, subject, body); err != nil {
			fmt.Printf("Failed to send email for notification %d: %v\n", notif.Id, err)
			continue
		}

		emailsSent[notif.Id] = true
		fmt.Printf("Report email sent for notification %d\n", notif.Id)
	}

	return &pb.NotificationList{Notifications: n}, nil
}

func (s *server) GetSellerNotifications(ctx context.Context, _ *pb.Empty) (*pb.NotificationList, error) {
	n, err := getNotificationsByType(ctx, "seller_new_product")
	if err != nil {
		return nil, err
	}
	return &pb.NotificationList{Notifications: n}, nil
}

func (s *server) GetEmailNotifications(ctx context.Context, _ *pb.Empty) (*pb.NotificationList, error) {
	n, err := getNotificationsByType(ctx, "email_update")
	if err != nil {
		return nil, err
	}
	return &pb.NotificationList{Notifications: n}, nil
}

func (s *server) GetMessageNotifications(ctx context.Context, _ *pb.Empty) (*pb.NotificationList, error) {
	n, err := getNotificationsByType(ctx, "message")
	if err != nil {
		return nil, err
	}
	return &pb.NotificationList{Notifications: n}, nil
}

func (s *server) MarkAsRead(ctx context.Context, req *pb.NotificationId) (*pb.Notification, error) {
	var n pb.Notification
	var date time.Time
	var userID int32
	err := db.QueryRow(ctx,
		"UPDATE notifications SET read = TRUE WHERE id=$1 RETURNING id, title, read, date, user_id",
		req.Id,
	).Scan(&n.Id, &n.Title, &n.Read, &date, &userID)
	if err != nil {
		return nil, fmt.Errorf("notification %d not found", req.Id)
	}
	n.Date = date.Format("2006-01-02")
	n.UserId = userID
	return &n, nil
}

func main() {
	initDB()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // local default
	}

	addr := fmt.Sprintf(":%s", port)
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterNotificationServiceServer(s, &server{})
	fmt.Println("Backend running on gRPC :8080")

	if err := s.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
