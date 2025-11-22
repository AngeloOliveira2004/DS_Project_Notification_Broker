import React, { useEffect, useState } from "react";
import "./Preferences.css";
import { getPreferences, updatePreferences } from "../api/notifications";

export default function Preferences({ userId }) {
  const [prefs, setPrefs] = useState({
    email_notifications: false,
    push_notifications: false,
    sound_enabled: false,
    language: "en",
  });
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState(null);
  const [message, setMessage] = useState("");

  useEffect(() => {
    const load = async () => {
      try {
        const data = await getPreferences(userId);
        setPrefs((prev) => ({
          ...prev,
          ...data,   // merge Firestore data on top of defaults
        }));
      } catch (err) {
        console.error("Failed to load preferences:", err);
        setError("Failed to load preferences");
      } finally {
        setLoading(false);
      }
    };
    load();
  }, [userId]);

  const handleChange = (e) => {
    const { name, type, checked, value } = e.target;
    setPrefs((prev) => ({
      ...prev,
      [name]: type === "checkbox" ? checked : value,
    }));
  };

  const handleSave = async () => {
    try {
      setSaving(true);
      await updatePreferences(userId, prefs);
      setMessage("Preferences saved successfully ✅");
      setTimeout(() => setMessage(""), 3000);
    } catch (err) {
      console.error("Error saving preferences:", err);
      setError("Failed to save preferences");
    } finally {
      setSaving(false);
    }
  };

  if (loading) return <p className="prefs-loading">Loading preferences...</p>;
  if (error) return <p className="prefs-error">{error}</p>;

  return (
    <div className="preferences-container">
      <h2 className="prefs-title">Notification Preferences</h2>

      <div className="prefs-group">
        <label className="prefs-item">
          <input
            type="checkbox"
            name="email_notifications"
            checked={prefs.email_notifications}
            onChange={handleChange}
          />
          Email Notifications
        </label>

        <label className="prefs-item">
          <input
            type="checkbox"
            name="push_notifications"
            checked={prefs.push_notifications}
            onChange={handleChange}
          />
          Push Notifications
        </label>

        <label className="prefs-item">
          <input
            type="checkbox"
            name="sound_enabled"
            checked={prefs.sound_enabled}
            onChange={handleChange}
          />
          Sound Enabled
        </label>

        <label className="prefs-item">
          Language:
          <select
            name="language"
            value={prefs.language}
            onChange={handleChange}
            className="prefs-select"
          >
            <option value="en">English</option>
            <option value="pt">Português</option>
            <option value="es">Español</option>
          </select>
        </label>
      </div>

      {message && <p className="prefs-message">{message}</p>}
      {error && <p className="prefs-error">{error}</p>}

      <button onClick={handleSave} disabled={saving} className="prefs-save-btn">
        {saving ? "Saving..." : "Save Preferences"}
      </button>
    </div>
  );
}