export function readSecret(key: string): Promise<string | null> {
  return Promise.resolve(localStorage.getItem(key));
}

export function writeSecret(key: string, value: string): Promise<void> {
  localStorage.setItem(key, value);
  return Promise.resolve();
}

export function deleteSecret(key: string): Promise<void> {
  localStorage.removeItem(key);
  return Promise.resolve();
}
