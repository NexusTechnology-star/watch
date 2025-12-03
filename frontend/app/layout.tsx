import "./globals.css";
import { Metadata } from "next";
import KeycloakProvider from "../src/providers/KeycloakProvider";

export const metadata: Metadata = {
  title: "Watch Dashboard",
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body>
        <KeycloakProvider>{children}</KeycloakProvider>
      </body>
    </html>
  );
}
