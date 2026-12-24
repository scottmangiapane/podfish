import { useState } from "react";
import { Pressable } from "react-native";

import Sheet, { SheetItem } from "@/components/Sheet";
import Text from "@/components/Text";
import { playback, RATES } from "@/player/playback";
import { useColors } from "@/theme";

export default function SpeedButton() {
  const colors = useColors();
  const current = playback.use((state) => state.rate);
  const [open, setOpen] = useState(false);

  function choose(rate: number) {
    playback.setRate(rate);
    setOpen(false);
  }

  return (
    <>
      <Pressable
        accessibilityLabel={`Playback speed, ${current}x`}
        accessibilityRole="button"
        onPress={() => setOpen(true)}
        style={{ backgroundColor: colors.card, borderRadius: 22, justifyContent: "center", minHeight: 44, paddingHorizontal: 18 }}
      >
        <Text weight="semibold">{current}x</Text>
      </Pressable>
      {open && (
        <Sheet onClose={() => setOpen(false)} title="Playback speed">
          {RATES.map((rate) => (
            <SheetItem key={rate} label={`${rate}x`} onPress={() => choose(rate)} selected={rate === current} />
          ))}
        </Sheet>
      )}
    </>
  );
}
