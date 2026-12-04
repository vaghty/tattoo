import type { Appointment } from '@/lib/api/contract';

function isOpen(appointment: Appointment) {
  return appointment.status === 'confirmed' || appointment.status === 'in_progress';
}

export function needsFollowUp(appointment: Appointment, now: number) {
  // A past time is not a cancellation, no-show, or completed service.
  return isOpen(appointment) && Date.parse(appointment.ends_at) <= now;
}

export function planToday(appointments: readonly Appointment[], now: number) {
  const timeline = [...appointments].sort((a, b) => Date.parse(a.starts_at) - Date.parse(b.starts_at));
  const upcoming: Appointment[] = [];
  const followUp: Appointment[] = [];

  for (const appointment of timeline) {
    if (!isOpen(appointment)) continue;
    (needsFollowUp(appointment, now) ? followUp : upcoming).push(appointment);
  }

  return {
    timeline,
    remaining: [...upcoming, ...followUp],
    next: upcoming.find(appointment => appointment.status === 'in_progress') ?? upcoming[0]
      ?? followUp.find(appointment => appointment.status === 'in_progress') ?? followUp[0],
  };
}
