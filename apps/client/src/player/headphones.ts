import { requireOptionalNativeModule } from "expo";
import type { AudioPlayer } from "expo-audio";

interface THeadphones {
  /** Makes the next and previous buttons skip forward and back. */
  useForSkipping(audio: AudioPlayer): void;
}

/** Our own Android module, in modules/headphones. It's null on other platforms. */
export const headphones = requireOptionalNativeModule<THeadphones>("Headphones");
