"use client";
import { useEffect, useRef, useState } from "react";
import { Button } from "./ui/button";

export function AuthenticatorEnrollment({
  secret,
  username,
  onContinue,
  onBack,
}: {
  secret: string;
  username: string;
  onContinue: () => void;
  onBack: () => void;
}) {
  const canvas = useRef<HTMLCanvasElement>(null);
  const [message, setMessage] = useState("");
  const uri = `otpauth://totp/${encodeURIComponent(`Vaghty:${username}`)}?${new URLSearchParams({ secret, issuer: "Vaghty", algorithm: "SHA1", digits: "6", period: "30" })}`;
  useEffect(() => {
    let active = true;
    void import("qrcode")
      .then(async ({ default: QRCode }) => {
        if (!active || !canvas.current) return;
        await QRCode.toCanvas(canvas.current, uri, {
          width: 240,
          margin: 4,
          errorCorrectionLevel: "M",
          color: { dark: "#000000ff", light: "#ffffffff" },
        });
      })
      .catch(() => {
        if (active)
          setMessage(
            "نمایش QR ممکن نشد؛ کلید زیر را به‌صورت دستی در رمزساز وارد کنید.",
          );
      });
    return () => {
      active = false;
    };
  }, [uri]);
  return (
    <section
      className="authenticator-enrollment"
      aria-label="راه‌اندازی ورود دومرحله‌ای"
    >
      <p>
        هنوز رمزساز حساب شما راه‌اندازی نشده است. ابتدا این دو مرحله را انجام
        دهید:
      </p>
      <ol>
        <li>
          در برنامهٔ رمزساز تلفن خود، افزودن حساب و اسکن QR را انتخاب کنید.
        </li>
        <li>
          این QR را اسکن کنید تا حساب <bdi>Vaghty: {username}</bdi> اضافه شود.
        </li>
      </ol>
      <div className="authenticator-qr">
        <canvas
          ref={canvas}
          width={240}
          height={240}
          role="img"
          aria-label="QR راه‌اندازی رمزساز"
        />
      </div>
      <p>
        اگر امکان اسکن ندارید، این کلید را به‌صورت دستی با نوع «زمان‌محور» وارد
        کنید:
      </p>
      <code className="authenticator-key" dir="ltr">
        {secret}
      </code>
      <Button
        type="button"
        variant="outline"
        onClick={async () => {
          try {
            await navigator.clipboard.writeText(secret);
            setMessage("کلید کپی شد.");
          } catch {
            setMessage("کلید را انتخاب و به‌صورت دستی کپی کنید.");
          }
        }}
      >
        کپی کلید راه‌اندازی
      </Button>
      <p className="muted">
        این QR و کلید فقط روی دستگاه شما ساخته می‌شوند. آن‌ها را با دیگران به
        اشتراک نگذارید.
      </p>
      <p role="status">{message}</p>
      <Button type="button" onClick={onContinue}>
        حساب را به رمزساز اضافه کردم
      </Button>
      <Button type="button" variant="ghost" onClick={onBack}>
        بازگشت به ورود
      </Button>
    </section>
  );
}
