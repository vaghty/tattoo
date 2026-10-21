export type Service = { id: string; name: string; minutes: number; priceRial: number; depositPercent: number };
export const services: Service[] = [
  { id: "hair", name: "کوتاهی و استایل مو", minutes: 45, priceRial: 3500000, depositPercent: 30 },
  { id: "beard", name: "اصلاح و فرم‌دهی ریش", minutes: 15, priceRial: 1500000, depositPercent: 20 },
  { id: "skin", name: "پاکسازی پوست", minutes: 30, priceRial: 4000000, depositPercent: 25 },
];
export type DemoPhoto = { id: string; title: string; alt: string; position: string };
export const demoBusiness = {
  name: 'آراد استودیو', owner: 'آراد', username: 'arad.studio', bio: 'مو و ریش، به سبک خودت.',
  address: 'تهران، یوسف‌آباد، خیابان نمونه', neighborhood: 'تهران، یوسف‌آباد',
  avatar: { id: 'barber', title: 'آراد، آرایشگر نمونه', alt: 'چهرهٔ آرایشگر با موی کوتاه و پیش‌بند در استودیوی نمایشی', position: '50% 40%' },
  studio: { id: 'studio', title: 'حال‌وهوای استودیو', alt: 'فضای نمایشی آرایشگاه با صندلی‌های چرمی، آینه و نور طبیعی', position: '50% 50%' },
};
export const posts: DemoPhoto[] = [
  { id: 'fade', title: 'فید پوست و استایل مو', alt: 'چهرهٔ مرد با فید پوست، موی تیرهٔ بافت‌دار و ریش کوتاه', position: '50% 40%' },
  { id: 'taper', title: 'تیپر کلاسیک', alt: 'نمای سه‌رخ مرد با تیپر کلاسیک و موی مرتب با فرق کنار', position: '50% 40%' },
  { id: 'crop', title: 'کراپ بافت‌دار', alt: 'چهرهٔ مرد با موی کراپ بافت‌دار و فید میانی', position: '50% 40%' },
  { id: 'curls', title: 'فر طبیعی و فید پایین', alt: 'نمای سه‌رخ مرد با فر طبیعی تیره و فید پایین', position: '50% 40%' },
  { id: 'scissor', title: 'کوتاهی با قیچی', alt: 'نمای سه‌رخ مرد با موی قهوه‌ای موج‌دار و کوتاهی لایه‌ای با قیچی', position: '50% 40%' },
  { id: 'beard', title: 'فرم‌دهی ریش', alt: 'نمای سه‌رخ مرد با ریش کامل فرم‌داده‌شده و موی تیپر کوتاه', position: '50% 40%' },
];
export const stories: DemoPhoto[] = [posts[0], demoBusiness.studio];
export const demoAppointments = [
  { id: 'first', client: 'سامان', start: 600, serviceIds: ['hair'], completed: true },
  { id: 'next', client: 'نیما', start: 660, serviceIds: ['hair', 'beard'], completed: false },
  { id: 'afternoon', client: 'مهدی', start: 780, serviceIds: ['hair', 'skin'], completed: false },
];
export function appointmentSummary(serviceIds: string[]) { return quote(services.filter(service => serviceIds.includes(service.id))); }
export const fa = (value: number) => value.toLocaleString("fa-IR");
export const toman = (rial: number) => fa(Math.round(rial / 10));
export function quote(selected: Service[]) {
  const total = selected.reduce((sum, item) => sum + item.priceRial, 0);
  const minutes = selected.reduce((sum, item) => sum + item.minutes, 0);
  const deposit = selected.reduce((sum, item) => sum + Math.floor((item.priceRial * item.depositPercent + 500) / 1000) * 10, 0);
  const fee = 0;
  return { total, minutes, deposit, fee, payable: deposit + fee };
}
export function availableSlots(minutes: number, day: number) {
  if (minutes <= 0) return [];
  const busy = day === 0 ? demoAppointments.map(appointment => [appointment.start, appointment.start + appointmentSummary(appointment.serviceIds).minutes]) : [[630, 720], [840, 900]];
  return Array.from({ length: 19 }, (_, index) => 540 + index * 30)
    .filter(start => start + minutes <= 1140 && !busy.some(([from, to]) => start < to && start + minutes > from));
}
export function clock(minutes: number) { return `${fa(Math.floor(minutes / 60))}:${fa(minutes % 60).padStart(2, "۰")}`; }
