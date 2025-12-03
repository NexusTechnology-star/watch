"use client";

import { useEffect } from "react";
import axios from "axios";

export default function CallbackPage() {
  useEffect(() => {
    const url = new URL(window.location.href);
    const code = url.searchParams.get("code");

    if (!code) return;

    axios
      .get(`http://localhost:8080/auth/callback?code=${code}`, {
        withCredentials: true,
      })
      .then(() => {
        window.location.href = "/";
      })
      .catch((err) => {
        console.error("Callback error:", err);
      });
  }, []);

  return <p style={{ padding: 40 }}>Processing login…</p>;
}
