package db

import (
	"context"
	"log"
	"time"

	"cloud.google.com/go/firestore"
)

type DB struct {
	Client *firestore.Client
}

func NewDB(projectID string) *DB {
	log.Printf("[Firestore] Initializing Firestore client for project: %s", projectID)

	ctx := context.Background()

	client, err := firestore.NewClient(ctx, projectID)
	if err != nil {
		log.Fatalf("Failed to connect to Firestore: %v", err)
	}

	log.Printf("[Firestore] Connected successfully")

	return &DB{Client: client}
}

func (db *DB) SaveNotification(notif Notification) (string, error) {
	log.Printf("[Firestore] Saving notification for user %s (type=%s)", notif.UserID, notif.Type)

	ctx := context.Background()

	if notif.CreatedAt.IsZero() {
		notif.CreatedAt = time.Now()
	}

	docRef, _, err := db.Client.
		Collection("users").
		Doc(notif.UserID).
		Collection("notifications").
		Add(ctx, notif)

	if err != nil {
		log.Printf("[Firestore] ERROR saving notification for user %s: %v", notif.UserID, err)
	} else {
		log.Printf("[Firestore] Notification saved successfully for user %s", notif.UserID)
	}

	return docRef.ID, nil
}

func (db *DB) GetNotifications(userID string) ([]map[string]interface{}, error) {
	log.Printf("[Firestore] Retrieving all notifications for user %s", userID)

	ctx := context.Background()

	docs, err := db.Client.
		Collection("users").
		Doc(userID).
		Collection("notifications").
		OrderBy("created_at", firestore.Desc).
		Documents(ctx).
		GetAll()

	if err != nil {
		log.Printf("[Firestore] ERROR fetching notifications for user %s: %v", userID, err)
		return []map[string]interface{}{}, err
	}

	log.Printf("[Firestore] Retrieved %d notifications for user %s", len(docs), userID)
	var result []map[string]interface{}
	for _, d := range docs {
		data := d.Data()
		data["id"] = d.Ref.ID // Add Firestore document ID
		result = append(result, data)
	}

	return result, nil
}

func (db *DB) MarkNotificationSeen(userID, notifID string) error {
	log.Printf("[Firestore] Marking notification %s as seen for user %s", notifID, userID)

	ctx := context.Background()

	_, err := db.Client.
		Collection("users").
		Doc(userID).
		Collection("notifications").
		Doc(notifID).
		Update(ctx, []firestore.Update{
			{Path: "seen", Value: true},
		})

	if err != nil {
		log.Printf("[Firestore] ERROR marking notification %s as seen: %v", notifID, err)
	} else {
		log.Printf("[Firestore] Notification %s marked as seen", notifID)
	}

	return err
}

func (db *DB) GetPreferences(userID string) (map[string]interface{}, error) {
	log.Printf("[Firestore] Fetching preferences for user %s", userID)

	ctx := context.Background()

	snap, err := db.Client.
		Collection("users").
		Doc(userID).
		Collection("preferences").
		Doc("prefs").
		Get(ctx)

	if err != nil {
		log.Printf("[Firestore] ERROR fetching preferences for user %s: %v", userID, err)
		return nil, err
	}

	log.Printf("[Firestore] Preferences fetched for user %s", userID)
	return snap.Data(), nil
}

func (db *DB) UpdatePreferences(userID string, prefs map[string]interface{}) error {
	log.Printf("[Firestore] Updating preferences for user %s: %+v", userID, prefs)

	ctx := context.Background()

	_, err := db.Client.
		Collection("users").
		Doc(userID).
		Collection("preferences").
		Doc("prefs").
		Set(ctx, prefs, firestore.MergeAll)

	if err != nil {
		log.Printf("[Firestore] ERROR updating preferences for user %s: %v", userID, err)
	} else {
		log.Printf("[Firestore] Preferences updated successfully for user %s", userID)
	}

	return err
}

func ParseTimestamp(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}
	}
	return t
}
