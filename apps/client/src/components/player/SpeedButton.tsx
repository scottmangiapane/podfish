import { useState } from "react";

import Sheet, { SheetItem } from "@/components/Sheet";
import Text from "@/components/Text";
import Touchable from "@/components/Touchable";
import { playback, RATES } from "@/player/playback";
import { useColors } from "@/theme";

interface TProps {
  plain?: boolean; // For when it's already on a card.
}

export default function SpeedButton({ plain = false }: TProps) {
  const colors = useColors();
  const current = playback.use((state) => state.rate);
  const [open, setOpen] = useState(false);

  function choose(rate: number) {
    playback.setRate(rate);
    setOpen(false);
  }

  return (
    <>
      <Touchable
        accessibilityLabel={`Playback speed, ${current}x`}
        accessibilityRole="button"
        onPress={() => setOpen(true)}
        style={{
          alignItems: "center",
          backgroundColor: plain ? undefined : colors.card,
          borderRadius: 22,
          justifyContent: "center",
          minHeight: 44,
          minWidth: 52, // So that nothing moves when the speed changes.
          paddingHorizontal: plain ? 0 : 16,
        }}
      >
        <Text weight="semibold">{current}x</Text>
      </Touchable>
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
