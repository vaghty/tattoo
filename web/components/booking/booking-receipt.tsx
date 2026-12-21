"use client";
import dynamic from "next/dynamic";
import { CalendarDays, Check, Download } from "lucide-react";
import { Button } from "@/components/ui/button";
import type { authClient } from "@/lib/api/auth";
import type { Booking, Quote } from "./types";
import { toman } from "./format";
import { QuoteDetails } from "./quote-details";

const AppointmentRating = dynamic(
  () => import("./appointment-rating").then((m) => m.AppointmentRating),
  { ssr: false },
);
const BookingFunds = dynamic(
  () => import("@/components/money/booking-funds").then((m) => m.BookingFunds),
  { ssr: false, loading: () => <p role="status">در حال آماده‌کردن پرداخت…</p> },
);

type ReceiptProps = {
  booking: Booking;
  quote: Quote;
  publicURL: string;
  celebrate: boolean;
  complete: boolean;
  busy: boolean;
  customer: ReturnType<typeof authClient>;
  onRefresh: () => void;
};
export function BookingReceipt({
  booking,
  quote,
  publicURL,
  celebrate,
  complete,
  busy,
  customer,
  onRefresh,
}: ReceiptProps) {
  const receiptCopy =
    booking.status === "completed"
      ? "خدمتت انجام شده است؛ جزئیات نوبتت اینجاست."
      : booking.status === "in_progress"
        ? "خدمتت در حال انجام است؛ جزئیات نوبتت اینجاست."
        : booking.status === "confirmed"
          ? "منتظرت هستیم؛ جزئیات نوبتت اینجاست."
          : booking.status === "cancelled"
            ? "این نوبت لغو شده است."
            : "این نوبت هنوز تأیید نشده است.";
  return (
    <>
      <div
        className={"booking-success " + (!complete ? "cancelled" : "")}
        data-celebrate={celebrate && booking.status === "confirmed"}
      >
        <span>
          {complete ? <Check size={32} /> : <CalendarDays size={32} />}
        </span>
        <p role="status">{receiptCopy}</p>
        <small>شمارهٔ پیگیری</small>
        <bdi>{booking.id}</bdi>
      </div>
      <QuoteDetails quote={quote} />
      {quote.policy_version !== "schedule-v1" && <><p className="booking-policy">
        {booking.payment_mode === "mock"
          ? "پرداخت شبیه‌سازی شده است. مبلغ برداشت‌شده: صفر تومان."
          : booking.payment_mode === "wallet"
            ? "جزئیات پرداخت در پایین نمایش داده شده است."
            : "مبلغ برداشت‌شده: صفر تومان."}{" "}
        قیمت کل خدمات: {toman(quote.total_rial)}
      </p>
      {booking.payment_mode !== "mock" ? (
        <BookingFunds api={customer} booking={booking} onUpdate={onRefresh} />
      ) : null}
      </>}
      <div className="booking-receipt-actions">
        {!complete && (quote.policy_version !== "schedule-v1" || booking.status === "cancelled") ? (
          <Button asChild>
            <a
              href={
                "/booking/?business=" +
                encodeURIComponent(quote.username) +
                "&services=" +
                encodeURIComponent(quote.services.map((s) => s.id).join(","))
              }
            >
              انتخاب زمان تازه
            </a>
          </Button>
        ) : null}
        {complete ? (
          <>
            <Button variant="outline" onClick={() => downloadCalendar(booking)}>
              <Download size={16} />
              افزودن به تقویم
            </Button>
            <AppointmentRating id={booking.id} />
          </>
        ) : null}
        {booking.booking_request_id && (
          <Button asChild variant="outline">
            <a
              href={
                "/booking/?request=" +
                encodeURIComponent(booking.booking_request_id)
              }
            >
              برگشت به درخواست نوبت
            </a>
          </Button>
        )}
        <Button asChild>
          <a href={publicURL}>بازگشت به صفحهٔ آرایشگاه</a>
        </Button>
        <button className="text-action" disabled={busy} onClick={onRefresh}>
          به‌روزرسانی وضعیت
        </button>
      </div>
    </>
  );
}
function downloadCalendar(b: Booking) {
  const q = b.quote,
    escape = (v: string) =>
      v
        .replace(/\\/g, "\\\\")
        .replace(/\n/g, "\\n")
        .replace(/,/g, "\\,")
        .replace(/;/g, "\\;"),
    stamp = (s: string) =>
      new Date(s)
        .toISOString()
        .replace(/[-:]/g, "")
        .replace(/\.\d{3}/, "");
  const text = [
    "BEGIN:VCALENDAR",
    "VERSION:2.0",
    "PRODID:-//Vaghty//Bookings//FA",
    "BEGIN:VEVENT",
    "UID:" + b.id + "@vaghty",
    "DTSTAMP:" + stamp(new Date().toISOString()),
    "DTSTART:" + stamp(q.starts_at),
    "DTEND:" + stamp(q.ends_at),
    "SUMMARY:" +
      escape(
        q.business_name + " - " + q.services.map((s) => s.name).join("، "),
      ),
    "LOCATION:" + escape(q.address),
    "DESCRIPTION:" +
      escape(
        "شماره نوبت: " +
          b.id +
          (q.policy_version === "schedule-v1" ? "" : b.payment_mode === "mock"
            ? "\nپرداخت آزمایشی؛ مبلغی برداشت نشده است."
            : "\nجزئیات پرداخت در حساب مشتری ثبت شده است."),
      ),
    "END:VEVENT",
    "END:VCALENDAR",
  ].join("\r\n");
  const url = URL.createObjectURL(
    new Blob([text], { type: "text/calendar;charset=utf-8" }),
  );
  const a = document.createElement("a");
  a.href = url;
  a.download = "vaghty-booking.ics";
  a.click();
  URL.revokeObjectURL(url);
}
