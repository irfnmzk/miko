import * as SecureStore from "expo-secure-store";

export function readSecret(key: string): Promise<string | null> {
  return SecureStore.getItemAsync(key);
}

export function writeSecret(key: string, value: string): Promise<void> {
  return SecureStore.setItemAsync(key, value);
}

export function deleteSecret(key: string): Promise<void> {
  return SecureStore.deleteItemAsync(key);
}
