export const OTP_LENGTH = 6;

function asciiDigits(value: string) {
  return value
    .replace(/[۰-۹]/g, digit => String(digit.charCodeAt(0) - 0x06f0))
    .replace(/[٠-٩]/g, digit => String(digit.charCodeAt(0) - 0x0660));
}

// Keep the value textual: a leading zero is part of the credential.
export function otpDigits(value: string) {
  return asciiDigits(value).replace(/[^0-9]/g, '').slice(0, OTP_LENGTH + 1);
}

// Match the accepted Iranian mobile conventions without loosening validation.
// Only the server's canonical profile value may establish recovery ownership.
export function otpPhoneMatches(input: string, canonical: string) {
  const clean = asciiDigits(input.trim()).replace(/[ ()-]/g, '');
  const candidate = clean.startsWith('0098') ? '+98' + clean.slice(4)
    : clean.startsWith('09') ? '+98' + clean.slice(1) : clean;
  return /^\+989[0-9]{9}$/.test(candidate) && candidate === canonical;
}
