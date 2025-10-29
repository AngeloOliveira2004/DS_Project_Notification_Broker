import {
  getAllNotifications,
  getOrderNotifications,
  getWishlistNotifications,
  getReportNotifications,
  getSellerNewProductNotifications,
  getEmailUpdates,
  getMessageNotifications,
  markAsRead,
} from "./api.js";

const container = document.getElementById("notifications");
let displayedIds = new Set();

// Endpoints available
const SOURCES = [
  getAllNotifications,              // Generic notifications
  getOrderNotifications,            // Orders & sales
  getWishlistNotifications,         // Wishlist items available
  getReportNotifications,           // Reports (for admins)
  getSellerNewProductNotifications, // Subscribed sellers
  getEmailUpdates,                  // Email promotions
  getMessageNotifications,          // New messages
];

// Fetch from all sources and merge results
async function fetchAllNotifications() {
  const results = await Promise.allSettled(SOURCES.map((fn) => fn()));
  const all = results
    .filter((r) => r.status === "fulfilled")
    .flatMap((r) => r.value);
  return all.sort((a, b) => new Date(b.date) - new Date(a.date));
}

// Load notifications from all sources
async function loadNotifications() {
  console.log(1);
  try {
    const notifications = await fetchAllNotifications();
    render(notifications);
  } catch (err) {
    console.error("Failed to load notifications:", err);
    container.innerHTML = `<p style="color:red;">${err.message}</p>`;
  }
}

// ---- Rendering ----
function render(notifications) {
  container.innerHTML = "";

  if (!notifications || notifications.length === 0) {
    container.innerHTML = "<p>No notifications found.</p>";
    return;
  }

  notifications.forEach((n) => {
    const div = document.createElement("div");
    div.className = `notification ${n.read ? "read" : ""}`;
    div.innerHTML = `
      <div>
        <strong>${n.title}</strong><br>
        <small>${n.date}</small>
      </div>
      ${
        !n.read
          ? `<button data-id="${n.id}">Mark as read</button>`
          : "<small>✅ Read</small>"
      }
    `;
    container.appendChild(div);
  });

  document.querySelectorAll("button[data-id]").forEach((btn) => {
    btn.addEventListener("click", async () => {
      await markAsRead(btn.dataset.id);
      // Just reload notifications; no need to manipulate displayedIds
      loadNotifications();
    });
  });
}

// ---- Polling (easy to replace with WebSockets later) ----
const POLL_INTERVAL_MS = 50000; // 5 seconds
loadNotifications();
setInterval(loadNotifications, POLL_INTERVAL_MS);