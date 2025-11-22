const API_BASE = "https://notifications-backend-112403856761.europe-west2.run.app/"

// Simple wrapper for fetch with error handling
async function safeFetch(url, options = {}) {
  const res = await fetch(url, options);
  if (!res.ok) throw new Error(`Request failed: ${res.status}`);
  return res.json();
}

// ---------------------------
// Notifications Endpoints
// ---------------------------

// Get all notifications for a user
export async function getAllNotifications(userId) {
  return safeFetch(`${API_BASE}/${userId}/notifications`);
}

// Get unseen notifications for a user
export async function getUnseenNotifications(userId) {
  return safeFetch(`${API_BASE}/${userId}/notifications/unseen`);
}

// Mark a specific notification as seen
export async function markNotificationAsSeen(userId, notificationId) {
  return safeFetch(`${API_BASE}/${userId}/notifications/${notificationId}/seen`, {
    method: "PATCH",
    headers: { "Content-Type": "application/json" },
  });
}

// ---------------------------
// Preferences Endpoints
// ---------------------------

// Get user preferences
export async function getPreferences(userId) {
  return safeFetch(`${API_BASE}/${userId}/preferences`);
}

// Update user preferences
export async function updatePreferences(userId, preferences) {
  return safeFetch(`${API_BASE}/${userId}/preferences`, {
    method: "PATCH",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(preferences),
  });
}