import { Link, usePathname, type Href } from "expo-router";
import { useState, type ReactNode } from "react";
import { FlatList, Pressable, TextInput, View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import { useSubscriptions } from "@/api/queries";
import Cover from "@/components/Cover";
import Icon from "@/components/Icon";
import Text, { FONTS } from "@/components/Text";
import { SECTIONS } from "@/navigation";
import { filterPodcasts } from "@/podcasts";
import { session } from "@/session";
import { RADIUS, useColors, useIsShort } from "@/theme";

export default function Sidebar() {
  const colors = useColors();
  const insets = useSafeAreaInsets();
  const isShort = useIsShort();
  const path = usePathname();
  const username = session.use((state) => state.user?.username);
  const { data: podcasts = [] } = useSubscriptions();
  const [search, setSearch] = useState("");
  const [searchFocused, setSearchFocused] = useState(false);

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
      {!isShort && (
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
            accessibilityLabel="Search your podcasts"
            onBlur={() => setSearchFocused(false)}
            onChangeText={setSearch}
            onFocus={() => setSearchFocused(true)}
            placeholder="Search your podcasts"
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
            value={search}
          />
        </View>
      )}
      {SECTIONS.filter(({ href }) => href !== "/you").map(({ href, icon, label }) => (
        <SidebarLink href={href} key={href} label={label} selected={path === href}>
          <Icon color={path === href ? "accent" : "text"} name={icon} />
        </SidebarLink>
      ))}
      {isShort ? <View style={{ flex: 1 }} /> : (
        <>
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
            <Link asChild href="/add">
              <Pressable accessibilityLabel="Add a podcast" style={{ alignItems: "center", height: 44, justifyContent: "center", width: 44 }}>
                <Icon name="add" />
              </Pressable>
            </Link>
          </View>
          <FlatList
            data={filterPodcasts(podcasts, search)}
            keyExtractor={(podcast) => podcast.podcast_id}
            ListEmptyComponent={search ? <Text color="dim" style={{ padding: 12 }}>No matches</Text> : undefined}
            renderItem={({ item }) => {
              const title = item.title || item.rss;
              return (
                <SidebarLink
                  href={{ pathname: "/podcasts/[id]", params: { id: item.podcast_id } }}
                  label={title}
                  selected={path === `/podcasts/${item.podcast_id}`}
                >
                  <Cover path={`/subscriptions/${item.podcast_id}/cover`} radius="small" size={32} title={title} url={item.image_url} />
                </SidebarLink>
              );
            }}
            style={{ flex: 1 }}
          />
        </>
      )}
      <View style={{ borderColor: colors.line, borderTopWidth: 1, paddingTop: 8 }}>
        <SidebarLink href="/you" label={username ?? "You"} selected={path.startsWith("/you")}>
          <Icon color={path.startsWith("/you") ? "accent" : "text"} name="person-outline" />
        </SidebarLink>
      </View>
    </View>
  );
}

interface TLinkProps {
  children: ReactNode;
  href: Href;
  label: string;
  selected: boolean;
}

function SidebarLink({ children, href, label, selected }: TLinkProps) {
  const colors = useColors();
  return (
    <Link asChild dismissTo href={href}>
      <Pressable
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
      </Pressable>
    </Link>
  );
}
