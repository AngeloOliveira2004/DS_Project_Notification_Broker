const API_BASE = "https://notifications-middleware-112403856761.europe-west2.run.app/api";


async function safeFetch(url, options = {}) {
  console.log("HERE")
  const res = await fetch(url, options);
  if (!res.ok) throw new Error(`Request failed: ${res.status}`);
  return res.json();
}


export async function getAllNotifications() {
  return safeFetch(`${API_BASE}/notifications/all`);
}

export async function getOrderNotifications() {
  return safeFetch(`${API_BASE}/orders`);
}

export async function getWishlistNotifications() {
  return safeFetch(`${API_BASE}/wishlist`);
}

export async function getReportNotifications() {
  return safeFetch(`${API_BASE}/reports`);
}

export async function getSellerNewProductNotifications() {
  return safeFetch(`${API_BASE}/subscriptions`);
}

export async function getEmailUpdates() {
  return safeFetch(`${API_BASE}/emails`);
}

export async function getMessageNotifications() {
  return safeFetch(`${API_BASE}/messages`);
}

export async function markAsRead(id) {
  return safeFetch(`${API_BASE}/notifications/${id}/read`, {
    method: "PATCH",
    headers: { "Content-Type": "application/json" },
  });
}
