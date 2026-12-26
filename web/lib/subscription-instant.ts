const dateFormat = new Intl.DateTimeFormat('fa-IR', { dateStyle: 'medium', timeStyle: 'short', timeZone: 'Asia/Tehran' });
export function subscriptionInstant(value: string) { return dateFormat.format(new Date(value)); }
