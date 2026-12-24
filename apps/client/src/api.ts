import { Platform } from 'react-native';
import type { Feed } from '../../server/src/types';

// 10.0.2.2 is how the Android emulator reaches the computer it runs on.
const SERVER_URL =
  process.env.EXPO_PUBLIC_SERVER_URL ??
  (Platform.OS === 'android' ? 'http://10.0.2.2:8787' : 'http://localhost:8787');

export async function fetchFeed(url: string): Promise<Feed> {
  let response: Response;
  try {
    response = await fetch(`${SERVER_URL}/feed?url=${encodeURIComponent(url)}`);
  } catch {
    throw new Error('Could not reach the server');
  }
  const body = await response.json();
  if (!response.ok) throw new Error(body.error ?? 'Something went wrong');
  return body as Feed;
}
