export type Service = { id: string; name: string; minutes: number; priceRial: number; depositPercent: number };
export const services: Service[] = [
  { id: "hair", name: "کوتاهی و استایل مو", minutes: 45, priceRial: 3500000, depositPercent: 30 },
  { id: "beard", name: "اصلاح و فرم‌دهی ریش", minutes: 15, priceRial: 1500000, depositPercent: 20 },
  { id: "skin", name: "پاکسازی پوست", minutes: 30, priceRial: 4000000, depositPercent: 25 },
];
export const fa = (value: number) => value.toLocaleString("fa-IR");
export const toman = (rial: number) => fa(Math.round(rial / 10));
export function quote(selected: Service[]) {
  const total = selected.reduce((sum, item) => sum + item.priceRial, 0);
  const minutes = selected.reduce((sum, item) => sum + item.minutes, 0);
  const deposit = selected.reduce((sum, item) => sum + Math.floor((item.priceRial * item.depositPercent + 50) / 100), 0);
  // CANON.fee.guarantee_pct / guarantee_cap_rial / guarantee_requires_deposit.
  const fee = deposit === 0 ? 0 : Math.min(Math.floor((total * 3 + 50) / 100), 1000000);
  return { total, minutes, deposit, fee, payable: deposit + fee };
}
export function availableSlots(minutes: number, day: number) {
  if (minutes <= 0) return [];
  const busy = day === 0 ? [[600, 660], [780, 870]] : [[630, 720], [840, 900]];
  return Array.from({ length: 17 }, (_, index) => 600 + index * 30)
    .filter(start => start + minutes <= 1140 && !busy.some(([from, to]) => start < to && start + minutes > from));
}
export function clock(minutes: number) { return `${fa(Math.floor(minutes / 60))}:${fa(minutes % 60).padStart(2, "۰")}`; }
