import { requireOptionalNativeModule } from "expo";
import { Platform } from "react-native";

interface TFileSaver {
  save(name: string, type: string, content: string): Promise<boolean>;
}

/** Our own Android module, in modules/file-saver. */
const fileSaver = requireOptionalNativeModule<TFileSaver>("FileSaver");

/** Returns false if the user cancels. Browsers don't tell us, so there it's always true. */
export async function saveFile(name: string, type: string, content: string) {
  if (Platform.OS !== "web") {
    if (!fileSaver) throw new Error("Saving files isn't supported on this device");
    return fileSaver.save(name, type, content);
  }
  const url = URL.createObjectURL(new Blob([content], { type }));
  const link = document.createElement("a");
  link.href = url;
  link.download = name;
  link.click();
  setTimeout(() => URL.revokeObjectURL(url), 60_000); // Some browsers are still reading it after the click.
  return true;
}
