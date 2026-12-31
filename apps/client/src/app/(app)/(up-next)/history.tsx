import { View } from "react-native";

import { useHistory } from "@/api/episodes";
import DayList from "@/components/episodes/DayList";
import TrackRow from "@/components/episodes/TrackRow";
import UnsubscribedRow from "@/components/episodes/UnsubscribedRow";
import { PageHeader } from "@/components/Page";
import { toTrack } from "@/player/Player";
import { splitByDay } from "@/podcasts/days";

export default function History() {
  const query = useHistory();

  return (
    <View style={{ flex: 1 }}>
      <PageHeader hasBack title="Recently played" />
      <DayList
        days={query.data && splitByDay(query.data, ({ listened_at }) => listened_at)}
        emptyText="Episodes show up here after you listen to them for a bit."
        getKey={(episode) => episode.episode_id}
        query={query}
        renderItem={(episode) => episode.not_subscribed
          ? <UnsubscribedRow episode={episode} />
          : <TrackRow showProgress track={toTrack(episode)} />}
      />
    </View>
  );
}
