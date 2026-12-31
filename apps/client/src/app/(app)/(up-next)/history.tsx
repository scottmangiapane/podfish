import { SectionList, View } from "react-native";

import { useHistory } from "@/api/episodes";
import LoadStatus from "@/components/LoadStatus";
import OfflineBar from "@/components/OfflineBar";
import { PageHeader } from "@/components/Page";
import Text from "@/components/Text";
import TrackRow from "@/components/TrackRow";
import UnsubscribedRow from "@/components/UnsubscribedRow";
import { splitByDay } from "@/days";
import { toTrack } from "@/player/Player";
import { usePagePadding } from "@/theme";
import { usePullToRefresh } from "@/usePullToRefresh";

export default function History() {
  const padding = usePagePadding();
  const query = useHistory();
  const pullToRefresh = usePullToRefresh(query.refetch);

  return (
    <View style={{ flex: 1 }}>
      <PageHeader hasBack title="Recently played" />
      <OfflineBar />
      {!query.data && <View style={{ padding }}><LoadStatus hasOfflineBar query={query} /></View>}
      {query.data && (
        <SectionList
          contentContainerStyle={{ padding, paddingTop: 8 }}
          keyExtractor={(episode) => episode.episode_id}
          ListEmptyComponent={<Text color="dim">Episodes show up here after you listen to them for a bit.</Text>}
          renderItem={({ item }) => item.not_subscribed
            ? <UnsubscribedRow episode={item} />
            : <TrackRow showProgress track={toTrack(item)} />}
          renderSectionFooter={() => <View style={{ height: 16 }} />}
          renderSectionHeader={({ section }) => <Text color="dim" role="heading" weight="semibold">{section.title}</Text>}
          sections={splitByDay(query.data, ({ listened_at }) => listened_at)}
          stickySectionHeadersEnabled={false}
          {...pullToRefresh}
        />
      )}
    </View>
  );
}
