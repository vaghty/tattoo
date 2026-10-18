import type { BusinessReport, ReportDay } from './api/client-records';

const dailyColumns = ['date', 'appointments', 'completed', 'cancelled', 'online_bookings', 'manual_bookings', 'scheduled_minutes', 'scheduled_value_rial', 'recorded_receipts_rial', 'online_receipts_rial', 'offline_receipts_rial', 'completed_outstanding_rial'] as const satisfies readonly (keyof ReportDay)[];
function cell(value: string | number): string {
  let text = String(value);
  // Defense in depth if a future field introduces spreadsheet formulas.
  if (/^[=+\-@\t\r]/.test(text)) text = "'" + text;
  return '"' + text.replaceAll('"', '""') + '"';
}

// Export only the aggregate daily allowlist. Never spread objects containing
// customer data. Monetary strings stay in exact Rial units, without Number().
export function reportCSV(report: BusinessReport): string {
  const headers = ['timezone', 'basis', 'generated_at', 'from', 'to', ...dailyColumns];
  const rows = report.days.map(day => [report.timezone, report.basis, report.generated_at, report.from, report.to, ...dailyColumns.map(key => day[key])]);
  return '\uFEFF' + [headers, ...rows].map(row => row.map(cell).join(',')).join('\r\n') + '\r\n';
}

export function downloadReportCSV(report: BusinessReport): void {
  const url = URL.createObjectURL(new Blob([reportCSV(report)], { type: 'text/csv;charset=utf-8' }));
  const link = document.createElement('a');
  link.href = url;
  link.download = `vaghty-report-${report.from}-${report.to}.csv`;
  link.click();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}
