import React, { useEffect, useState, useRef } from "react";
import { FiBell, FiSettings } from "react-icons/fi";
import "./Notifications.css";

import Preferences from "./Preferences";
import {
  getUnseenNotifications,
  markNotificationAsSeen,
} from "../api/notifications";

const WS_BASE = "wss://notifications-backend-112403856761.europe-west2.run.app/ws";

export default function Notifications({ userId }) {
  const [notifications, setNotifications] = useState([]);
  const [error, setError] = useState(null);
  const [open, setOpen] = useState(false);
  const [showPreferences, setShowPreferences] = useState(false);

  const dropdownRef = useRef(null);
  const ws = useRef(null);

  // --- Browser notification permission ---
  useEffect(() => {
    if ("Notification" in window && Notification.permission === "default") {
      Notification.requestPermission();
    }
  }, []);

  useEffect(() => {
    const load = async () => {
      try {
        const data = await getUnseenNotifications(userId);

        if (!data || !Array.isArray(data)) {
          setNotifications([]);
          return;
        }

        setNotifications(
          data.sort((a, b) => new Date(b.created_at) - new Date(a.created_at))
        );
      } catch (err) {
        console.error("Failed to load notifications:", err);
        setError(err.message);
      }
    };
    load();
  }, [userId]);

  // --- WebSocket connection ---
  useEffect(() => {
    const WS_BASE =
      "wss://notifications-backend-112403856761.europe-west2.run.app/ws";
    const url = `${WS_BASE}/${userId}`;

    console.log("[WebSocket] Connecting to:", url);
    ws.current = new WebSocket(url);

    ws.current.onopen = () => console.log("[WebSocket] Connected");

    ws.current.onmessage = (event) => {
      try {
        const data = JSON.parse(event.data);
        console.log("[WebSocket] New notification:", data);

        // Add new notification to top of list
        setNotifications((prev) => [data, ...prev]);

        // Trigger native browser notification
        if ("Notification" in window && Notification.permission === "granted") {
          new Notification(`New ${data.type} notification`, {
            body: data.payload,
          });
        }
      } catch (err) {
        console.error("Invalid WS message:", err);
      }
    };

    ws.current.onclose = () => console.log("[WebSocket] Disconnected");
    ws.current.onerror = (err) => console.error("[WebSocket] Error:", err);

    return () => ws.current?.close();
  }, [userId]);

  // --- Handle clicking outside dropdown ---
  useEffect(() => {
    function handleClickOutside(event) {
      if (dropdownRef.current && !dropdownRef.current.contains(event.target)) {
        setOpen(false);
      }
    }
    document.addEventListener("mousedown", handleClickOutside);
    return () => document.removeEventListener("mousedown", handleClickOutside);
  }, []);

  // --- Mark notification as read ---
  const handleMarkAsRead = async (n) => {
    try {
      await markNotificationAsSeen(userId, n.id);
      setNotifications((prev) =>
        prev.map((item) =>
          item.id === n.id ? { ...item, seen: true } : item
        )
      );
    } catch (err) {
      console.error("Error marking as read:", err);
    }
  };

  const unreadCount = notifications.filter((n) => !n.seen).length;

  return (
    <div className="notifications-container" ref={dropdownRef}>
      {/* BELL BUTTON */}
      <button onClick={() => setOpen((o) => !o)} className="bell-button">
        <FiBell size={24} color="#f4a261" />
        {unreadCount > 0 && (
          <span className="bell-badge">
            {unreadCount > 9 ? "9+" : unreadCount}
          </span>
        )}
      </button>

      {/* DROPDOWN PANEL */}
      {open && (
        <div className="dropdown">
          <div className="panel-header">
            <h3>{showPreferences ? "Preferences" : "Notifications"}</h3>

            <button
              className="settings-btn"
              onClick={() => setShowPreferences((p) => !p)}
            >
              {showPreferences ? "Back" : <FiSettings size={20} />}
            </button>
          </div>

          <div className="panel-body">
            {/* Show preferences */}
            {showPreferences ? (
              <Preferences userId={userId} />
            ) : (
              <>
                {error && <p className="error">{error}</p>}
                {notifications.length === 0 ? (
                  <p className="no-notifications">No notifications yet.</p>
                ) : (
                  <ul className="notification-list">
                    {notifications.map((n) => (
                      <li
                        key={n.id}
                        className={`notification-item ${n.seen ? "read" : ""}`}
                      >
                        <a
                              href={n.hyperlink || "#"}
                              target="_blank"
                              rel="noopener noreferrer"
                              onClick={() => handleMarkAsRead(n)}
                            >
                        <div className="notification-content">
                          <strong className="notification-type">
                            {n.type?.toUpperCase() || "UNKNOWN"}
                          </strong>

                          <p className="notification-payload">
                              {n.payload}
                          </p>

                          <small className="notification-date">
                            {new Date(n.created_at || Date.now()).toLocaleString()}
                          </small>
                        </div>
                        </a>
                        {!n.seen && (
                          <button
                            onClick={() => handleMarkAsRead(n)}
                            className="mark-button"
                          >
                            Mark
                          </button>
                        )}
                      </li>
                    ))}
                  </ul>
                )}
              </>
            )}
          </div>
        </div>
      )}
    </div>
  );
}