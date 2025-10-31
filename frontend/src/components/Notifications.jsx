import React, { useEffect, useState, useRef } from "react";
import {
  getAllNotifications,
  getOrderNotifications,
  getWishlistNotifications,
  getReportNotifications,
  getSellerNewProductNotifications,
  getEmailUpdates,
  getMessageNotifications,
  markAsRead,
} from "../api/notifications";

const SOURCES = [
  getAllNotifications,
  getOrderNotifications,
  getWishlistNotifications,
  getReportNotifications,
  getSellerNewProductNotifications,
  getEmailUpdates,
  getMessageNotifications,
];

export default function Notifications() {
  const [notifications, setNotifications] = useState([]);
  const [error, setError] = useState(null);
  const displayedIds = useRef(new Set());

  // Request browser notification permission
  useEffect(() => {
    if (!("Notification" in window)) return;

    if (Notification.permission === "default") {
      Notification.requestPermission();
    }
  }, []);

  // Polling logic
  useEffect(() => {
    let poller;

    const load = async () => {
      try {
        const results = await Promise.allSettled(SOURCES.map((fn) => fn()));
        const all = results
          .filter((r) => r.status === "fulfilled")
          .flatMap((r) => r.value)
          .sort((a, b) => new Date(b.date) - new Date(a.date));

        // Browser notifications for new ones
        all.forEach((n) => {
          if (!displayedIds.current.has(n.id)) {
            displayedIds.current.add(n.id);
            showBrowserNotification(n);
          }
        });

        setNotifications(all);
      } catch (err) {
        console.error("Failed to load notifications:", err);
        setError(err.message);
      }
    };

    // Start after 10 seconds
    const timeout = setTimeout(() => {
      load();
      poller = setInterval(load, 5000);
    }, 10000);

    return () => {
      clearTimeout(timeout);
      clearInterval(poller);
    };
  }, []);

  const handleMarkAsRead = async (id) => {
    await markAsRead(id);
    setNotifications((prev) =>
      prev.map((n) => (n.id === id ? { ...n, read: true } : n))
    );
  };

  return (
    <div className="max-w-xl mx-auto bg-white p-6 rounded-2xl shadow">
      <h1 className="text-2xl font-semibold mb-4 text-center">🔔 Notifications</h1>
      {error && <p className="text-red-600">{error}</p>}
      {notifications.length === 0 ? (
        <p>No notifications found.</p>
      ) : (
        <ul className="divide-y">
          {notifications.map((n) => (
            <li
              key={n.id}
              className={`flex justify-between items-center py-3 ${
                n.read ? "opacity-60" : ""
              }`}
            >
              <div>
                <strong>{n.title}</strong>
                <br />
                <small>{new Date(n.date).toLocaleString()}</small>
              </div>
              {n.read ? (
                <small>✅ Read</small>
              ) : (
                <button
                  onClick={() => handleMarkAsRead(n.id)}
                  className="bg-blue-600 text-white px-3 py-1 rounded-md hover:bg-blue-700"
                >
                  Mark as read
                </button>
              )}
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}

function showBrowserNotification(n) {
  if (Notification.permission === "granted") {
    new Notification("🔔 New Notification", {
      body: n.title,
      icon: "/icon.jpeg",
    });
  }
}
