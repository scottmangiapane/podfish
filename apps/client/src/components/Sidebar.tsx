import { Image } from "expo-image";
import { Link, usePathname, useRouter } from "expo-router";
import { useState } from "react";
import { TextInput, View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import Icon from "@/components/Icon";
import IconButton from "@/components/IconButton";
import Text, { FONTS } from "@/components/Text";
import Touchable from "@/components/Touchable";
import { SECTIONS, type TSection } from "@/navigation";
import { search } from "@/search";
import { session } from "@/session";
import { RADIUS, useColors } from "@/theme";
import { useSections } from "@/useSections";

const ACCOUNT = SECTIONS[SECTIONS.length - 1];

export default function Sidebar() {
  const colors = useColors();
  const insets = useSafeAreaInsets();
  const path = usePathname();
  const username = session.use((state) => state.user?.username);
  const router = useRouter();
  const text = search.use((state) => state.text);
  const [searchFocused, setSearchFocused] = useState(false);

  function openSearch() {
    if (path !== "/search") router.navigate("/search");
  }

  function clearSearch() {
    search.setText("");
    if (path !== "/search") return;
    if (router.canGoBack()) router.back();
    else router.replace("/");
  }

  return (
    <View
      style={{
        backgroundColor: colors.sidebar,
        gap: 4,
        paddingBottom: insets.bottom + 12,
        paddingLeft: insets.left + 12,
        paddingRight: 12,
        paddingTop: insets.top + 16,
        width: insets.left + 256,
      }}
    >
      <Link asChild dismissTo href="/">
        <Touchable
          accessibilityLabel="Podfish home"
          style={{
            alignItems: "center",
            alignSelf: "flex-start",
            flexDirection: "row",
            gap: 12,
            marginBottom: 8,
            minHeight: 44,
            paddingHorizontal: 8,
          }}
        >
          <Image aria-hidden contentFit="contain" source={require("@/../assets/logo.svg")} style={{ height: 32, width: 36 }} />
          <Text size={20} weight="bold">Podfish</Text>
        </Touchable>
      </Link>
      <View
        style={{
          alignItems: "center",
          backgroundColor: colors.background,
          borderColor: searchFocused ? colors.accent : colors.line,
          borderRadius: RADIUS.small,
          borderWidth: 1,
          flexDirection: "row",
          gap: 12,
          marginBottom: 8,
          paddingLeft: 8,
        }}
      >
        <View style={{ alignItems: "center", width: 32 }}><Icon color="dim" name="search" /></View>
        <TextInput
          accessibilityLabel="Search"
          onBlur={() => setSearchFocused(false)}
          onChangeText={(newText) => {
            search.setText(newText);
            if (newText) openSearch();
          }}
          onFocus={() => setSearchFocused(true)}
          onSubmitEditing={openSearch}
          placeholder="Search"
          placeholderTextColor={colors.dim}
          style={{
            color: colors.text,
            flex: 1,
            fontFamily: FONTS.regular,
            fontSize: 16,
            minHeight: 44,
            minWidth: 0,
            outlineStyle: "solid", // Browsers ignore the width without this.
            outlineWidth: 0, // The whole box is highlighted instead.
          }}
          submitBehavior="submit"
          value={text}
        />
        {text !== "" && <IconButton color="dim" icon="close" iconSize={20} label="Clear search" onPress={clearSearch} />}
      </View>
      {SECTIONS.filter((section) => section !== ACCOUNT).map((section) => <SidebarLink key={section.href} section={section} />)}
      <View style={{ flex: 1 }} />
      <View style={{ borderColor: colors.line, borderTopWidth: 1, paddingTop: 8 }}>
        <SidebarLink label={username} section={ACCOUNT} />
      </View>
    </View>
  );
}

interface TLinkProps {
  label?: string;
  section: TSection;
}

function SidebarLink({ section, label = section.label }: TLinkProps) {
  const colors = useColors();
  const { current, linkTo } = useSections();
  const selected = section === current;
  return (
    <Link asChild {...linkTo(section)}>
      <Touchable
        accessibilityLabel={label}
        accessibilityState={{ selected }}
        style={{
          alignItems: "center",
          backgroundColor: selected ? colors.selected : undefined,
          borderRadius: RADIUS.small,
          flexDirection: "row",
          gap: 12,
          minHeight: 44,
          paddingHorizontal: 8,
        }}
      >
        <View style={{ alignItems: "center", width: 32 }}><Icon color={selected ? "accent" : "text"} name={section.icon} /></View>
        <Text color={selected ? "accent" : "text"} numberOfLines={1} style={{ flex: 1 }} weight={selected ? "semibold" : "regular"}>
          {label}
        </Text>
      </Touchable>
    </Link>
  );
}
