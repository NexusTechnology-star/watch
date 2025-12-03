"use client";

export default function Page() {
  const login = () => {
    window.location.href =
      "http://localhost:8090/realms/watch-realm/protocol/openid-connect/auth" +
      "?client_id=watch-frontend" +
      "&redirect_uri=http://localhost:3001/auth/callback" +
      "&response_type=code" +
      "&scope=openid email profile";
  };

  return (
    <div style={{ padding: 40 }}>
      <h1>Welcome to WATCH 🔐</h1>
      <br />
      <button onClick={login} style={{ fontSize: "18px", cursor: "pointer" }}>
        Login with Keycloak
      </button>
    </div>
  );
}
