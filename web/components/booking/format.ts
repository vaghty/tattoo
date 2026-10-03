export function toman(rial: string | number) { return (Number(rial) / 10).toLocaleString('fa-IR', { maximumFractionDigits: 1 }) + ' تومان'; }
export function persianDate(date: string) { return new Date(date+'T12:00:00+03:30').toLocaleDateString('fa-IR', { timeZone:'Asia/Tehran',weekday:'long',day:'numeric',month:'long' }); }
export function addDays(date: string, amount: number) { const d=new Date(date+'T12:00:00Z'); d.setUTCDate(d.getUTCDate()+amount); return d.toISOString().slice(0,10); }
