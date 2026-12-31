import type { ReactElement, Ref } from "react";
import { SectionList, View } from "react-native";

import ListHeading from "@/components/ListHeading";
import LoadStatus from "@/components/LoadStatus";
import OfflineBar from "@/components/OfflineBar";
import Text from "@/components/Text";
import { usePullToRefresh } from "@/hooks/usePullToRefresh";
import { usePagePadding } from "@/layout";

interface TProps<T> {
  days?: { data: T[]; title: string }[]; // Missing until they've loaded.
  emptyText: string;
  getKey: (item: T) => string;
  query: { error: unknown; isFetching: boolean; refetch: () => Promise<unknown> };
  ref?: Ref<SectionList<T, { title: string }>>;
  renderItem: (item: T) => ReactElement;
}

/** The part of a page below its header, with episodes under the day they're from. */
export default function DayList<T>({ days, emptyText, getKey, query, ref, renderItem }: TProps<T>) {
  const padding = usePagePadding();
  const pullToRefresh = usePullToRefresh(query.refetch);

  return (
    <>
      <OfflineBar />
      {!days && <View style={{ padding }}><LoadStatus hasOfflineBar query={query} /></View>}
      {days && (
        <SectionList
          contentContainerStyle={{ padding, paddingTop: 8 }}
          keyExtractor={getKey}
          ListEmptyComponent={<Text color="dim">{emptyText}</Text>}
          ref={ref}
          renderItem={({ item }) => renderItem(item)}
          renderSectionFooter={() => <View style={{ height: 16 }} />}
          renderSectionHeader={({ section }) => <ListHeading>{section.title}</ListHeading>}
          sections={days}
          stickySectionHeadersEnabled={false}
          {...pullToRefresh}
        />
      )}
    </>
  );
}
