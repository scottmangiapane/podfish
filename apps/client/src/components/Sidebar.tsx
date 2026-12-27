import { Link, usePathname, useRouter, type Href } from "expo-router";
import { useState, type ReactNode } from "react";
import { FlatList, TextInput, View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import { useAddHref } from "@/api/discover";
import { useSubscriptions } from "@/api/podcasts";
import Cover from "@/components/Cover";
import Icon from "@/components/Icon";
import IconButton from "@/components/IconButton";
import Text, { FONTS } from "@/components/Text";
import Touchable from "@/components/Touchable";
import { SECTIONS } from "@/navigation";
import { podcastName } from "@/podcasts";
import { search } from "@/search";
import { session } from "@/session";
import { RADIUS, useColors } from "@/theme";

export default function Sidebar() {
  const addHref = useAddHref();
  const colors = useColors();
  const insets = useSafeAreaInsets();
  const path = usePathname();
  const username = session.use((state) => state.user?.username);
  const { data: podcasts = [] } = useSubscriptions();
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
      {SECTIONS.filter(({ href }) => href !== "/you").map(({ href, icon, label }) => (
        <SidebarLink dismissTo href={href} key={href} label={label} selected={path === href}>
          <Icon color={path === href ? "accent" : "text"} name={icon} />
        </SidebarLink>
      ))}
      <View
        style={{
          alignItems: "center",
          borderColor: colors.line,
          borderTopWidth: 1,
          flexDirection: "row",
          justifyContent: "space-between",
          marginTop: 8,
          paddingLeft: 8,
          paddingTop: 4,
        }}
      >
        <Text color="dim" role="heading" size={14} weight="semibold">Your podcasts</Text>
        <Link asChild href={addHref}>
          <Touchable accessibilityLabel="Add a podcast" style={{ alignItems: "center", height: 44, justifyContent: "center", width: 44 }}>
            <Icon name="add" />
          </Touchable>
        </Link>
      </View>
      <FlatList
        data={podcasts}
        keyExtractor={(podcast) => podcast.podcast_id}
        renderItem={({ item }) => {
          const title = podcastName(item);
          return (
            <SidebarLink
              href={{ pathname: "/(app)/(home)/podcasts/[id]", params: { id: item.podcast_id } }}
              label={title}
              selected={path === `/podcasts/${item.podcast_id}`}
            >
              <Cover path={`/subscriptions/${item.podcast_id}/cover`} radius="small" size={32} title={title} url={item.image_url} />
            </SidebarLink>
          );
        }}
        style={{ flex: 1 }}
      />
      <View style={{ borderColor: colors.line, borderTopWidth: 1, paddingTop: 8 }}>
        <SidebarLink dismissTo href="/you" label={username ?? "You"} selected={path.startsWith("/you")}>
          <Icon color={path.startsWith("/you") ? "accent" : "text"} name="person-outline" />
        </SidebarLink>
      </View>
    </View>
  );
}

interface TLinkProps {
  children: ReactNode;
  dismissTo?: boolean;
  href: Href;
  label: string;
  selected: boolean;
}

function SidebarLink({ children, dismissTo, href, label, selected }: TLinkProps) {
  const colors = useColors();
  return (
    <Link asChild dismissTo={dismissTo} href={href}>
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
        <View style={{ alignItems: "center", width: 32 }}>{children}</View>
        <Text color={selected ? "accent" : "text"} numberOfLines={1} style={{ flex: 1 }} weight={selected ? "semibold" : "regular"}>
          {label}
        </Text>
      </Touchable>
    </Link>
  );
}
