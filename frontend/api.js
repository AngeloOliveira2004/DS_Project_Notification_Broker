const API_BASE = "http://localhost:8080/api";

// Fetch all notifications (generic endpoint)
export async function getAllNotifications() {
  const res = await fetch(`${API_BASE}/notifications/all`);
  if (!res.ok) throw new Error("Failed to fetch notifications");
  return res.json();
}

// Seller-related notifications (Jumpseller)
export async function getOrderNotifications() {
  const res = await fetch(`${API_BASE}/orders`);
  return res.json();
}

// Wishlist item available
export async function getWishlistNotifications() {
  const res = await fetch(`${API_BASE}/wishlist`);
  return res.json();
}

// Reports for admin
export async function getReportNotifications() {
  const res = await fetch(`${API_BASE}/reports`);
  return res.json();
}

// Subscribed seller new product
export async function getSellerNewProductNotifications() {
  const res = await fetch(`${API_BASE}/subscriptions`);
  return res.json();
}

// Email promotions (for buyers)
export async function getEmailUpdates() {
  const res = await fetch(`${API_BASE}/emails`);
  return res.json();
}

// New messages (for logged-in users)
export async function getMessageNotifications() {
  const res = await fetch(`${API_BASE}/messages`);
  return res.json();
}

export async function markAsRead(id) {
  try {
    const res = await fetch(`${API_BASE}/notifications/${id}/read`, {
      method: "PATCH",
      headers: {
        "Content-Type": "application/json",
      },
    });

    if (!res.ok) throw new Error("Failed to mark as read");

    return await res.json();
  } catch (err) {
    console.error(err);
    throw err;
  }
}