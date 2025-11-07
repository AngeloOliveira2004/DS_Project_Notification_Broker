import React, { useEffect, useState, useRef } from "react";
import "./Notifications.css"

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
  const [open, setOpen] = useState(false);
  const displayedIds = useRef(new Set());
  const dropdownRef = useRef(null);

  // Ask for browser notification permission
  useEffect(() => {
    if (!("Notification" in window)) return;
    if (Notification.permission === "default") Notification.requestPermission();
  }, []);

  // Polling logic
  useEffect(() => {
    let poller;

    const load = async () => {
      try {
        const results = await Promise.allSettled(SOURCES.map((fn) => fn()));
        const fetched = results
          .filter((r) => r.status === "fulfilled")
          .flatMap((r) => r.value);

        // Filter only new notifications
        const newOnes = fetched.filter((n) => !displayedIds.current.has(n.id));

        if (newOnes.length > 0) {
          newOnes.forEach((n) => displayedIds.current.add(n.id));
          newOnes.forEach(showBrowserNotification);

          setNotifications((prev) => {
            const all = [...prev, ...newOnes];
            const unique = Array.from(new Map(all.map((n) => [n.id, n])).values());
            return unique.sort((a, b) => new Date(b.date) - new Date(a.date));
          });
        }
      } catch (err) {
        console.error("Failed to load notifications:", err);
        setError(err.message);
      }
    };

    const timeout = setTimeout(() => {
      load();
      poller = setInterval(load, 5000);
    }, 5000);

    return () => {
      clearTimeout(timeout);
      clearInterval(poller);
    };
  }, []);

  // Handle clicking outside dropdown to close
  useEffect(() => {
    function handleClickOutside(event) {
      if (dropdownRef.current && !dropdownRef.current.contains(event.target)) {
        setOpen(false);
      }
    }
    document.addEventListener("mousedown", handleClickOutside);
    return () => document.removeEventListener("mousedown", handleClickOutside);
  }, []);

  const handleMarkAsRead = async (id) => {
    await markAsRead(id);
    setNotifications((prev) =>
      prev.map((n) => (n.id === id ? { ...n, read: true } : n))
    );
  };

  const unreadCount = notifications.filter((n) => !n.read).length;

  return (
    <div className="notifications-container" ref={dropdownRef}>
      {/* Bell icon */}
      <button onClick={() => setOpen(o => !o)} className="bell-button">
        <span className="bell-icon">🔔</span>
        {unreadCount > 0 && (
          <span className="bell-badge">
            {unreadCount > 9 ? "9+" : unreadCount}
          </span>
        )}
      </button>

      {/* Dropdown */}
      {open && (
        <div className="dropdown">
          <h3 className="dropdown-title">Notifications</h3>
          {error && <p className="error">{error}</p>}
          {notifications.length === 0 ? (
            <p className="no-notifications">No notifications found.</p>
          ) : (
            <ul className="notification-list">
              {notifications.map(n => (
                <li key={n.id} className={`notification-item ${n.read ? "read" : ""}`}>
                  <div className="notification-content">
                    <strong className="notification-title">{n.title}</strong>
                    <small className="notification-date">{new Date(n.date).toLocaleString()}</small>
                  </div>
                  {!n.read && (
                    <button onClick={() => handleMarkAsRead(n.id)} className="mark-button">
                      Mark
                    </button>
                  )}
                </li>
              ))}
            </ul>
          )}
        </div>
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