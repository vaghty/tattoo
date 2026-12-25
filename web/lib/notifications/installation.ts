// Existing opaque browser installation identifier. Reading it never enrolls
// a device, touches Firebase, or prompts for permission.
export const installationKey = 'barbers-notification-installation';
export function storedInstallationID() {
  const value = localStorage.getItem(installationKey);
  return typeof value === 'string' && /^[0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12}$/.test(value) ? value : null;
}
