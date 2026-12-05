export const timeDigits = (value: string) => value.replace(/[۰-۹]/g, d => String(d.charCodeAt(0) - 1776)).replace(/[٠-٩]/g, d => String(d.charCodeAt(0) - 1632));
export function parseClock(value: string): string | null {
 const normalized = timeDigits(value.trim()).replace(/[：٫]/g, ':');
 const match = normalized.match(/^(\d{1,2}):(\d{2})$/) ?? normalized.match(/^(\d{2})(\d{2})$/);
 if (!match || Number(match[1]) > 23 || Number(match[2]) > 59) return null;
 return match[1].padStart(2, '0') + ':' + match[2];
}
export function dialValue(x: number, y: number, view: 'hours' | 'minutes') {
 const angle = (Math.atan2(y, x) + Math.PI / 2 + 2 * Math.PI) % (2 * Math.PI);
 if (view === 'minutes') return Math.round(angle / (2 * Math.PI) * 60) % 60;
 const hour = Math.round(angle / (2 * Math.PI) * 12) % 12;
 return Math.hypot(x, y) < 82 ? (hour === 0 ? 0 : hour + 12) : (hour === 0 ? 12 : hour);
}
