// Exact display only: preserve single-Rial precision without Number conversion.
export const money=(rial:string)=>/^[0-9]+$/.test(rial)?(BigInt(rial)/10n).toLocaleString('fa-IR')+(BigInt(rial)%10n?'٫'+(BigInt(rial)%10n).toLocaleString('fa-IR'):'')+' تومان':'قیمت نامعتبر';
