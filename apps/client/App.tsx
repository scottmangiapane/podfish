import { StatusBar } from 'expo-status-bar';
import { useState, useSyncExternalStore } from 'react';
import { ActivityIndicator, FlatList, Image, Pressable, StyleSheet, Text, TextInput, View } from 'react-native';
import type { Feed } from '../server/src/types';
import { fetchFeed } from './src/api';
import { formatTime } from './src/format';
import { SKIP_BACK_SECONDS, SKIP_FORWARD_SECONDS } from './src/player/Player';
import { playback, RATES } from './src/player/playback';

export default function App() {
  const [url, setUrl] = useState('https://feeds.npr.org/510289/podcast.xml');
  const [feed, setFeed] = useState<Feed | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  async function load() {
    setLoading(true);
    setError(null);
    try {
      setFeed(await fetchFeed(url.trim()));
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Something went wrong');
    } finally {
      setLoading(false);
    }
  }

  return (
    <View style={styles.screen}>
      <StatusBar style="light" />
      <View style={styles.form}>
        <TextInput
          style={styles.input}
          value={url}
          onChangeText={setUrl}
          onSubmitEditing={load}
          placeholder="RSS feed URL"
          placeholderTextColor="#8a8f98"
          accessibilityLabel="RSS feed URL"
          autoCapitalize="none"
          autoCorrect={false}
          inputMode="url"
        />
        <Button label="Load" onPress={load} disabled={loading} />
      </View>
      {loading && <ActivityIndicator color="#f43e37" />}
      {error && <Text style={styles.error}>{error}</Text>}
      {feed && (
        <FlatList
          style={styles.list}
          data={feed.episodes}
          keyExtractor={(episode, index) => `${episode.id}:${index}`}
          ListHeaderComponent={
            <View style={styles.header}>
              {feed.artworkUrl && <Image source={{ uri: feed.artworkUrl }} style={styles.artwork} />}
              <Text style={styles.heading}>{feed.title}</Text>
            </View>
          }
          renderItem={({ item }) => (
            <Pressable
              style={styles.row}
              accessibilityRole="button"
              accessibilityLabel={`Play ${item.title}`}
              onPress={() =>
                playback.playTrack({
                  id: item.id,
                  title: item.title,
                  podcastTitle: feed.title,
                  audioUrl: item.audioUrl,
                  artworkUrl: feed.artworkUrl,
                })
              }
            >
              <Text style={styles.title} numberOfLines={2}>{item.title}</Text>
              <Text style={styles.meta}>
                {[
                  item.publishedAt && new Date(item.publishedAt).toLocaleDateString(),
                  item.durationSeconds && formatTime(item.durationSeconds),
                ].filter(Boolean).join(' · ')}
              </Text>
            </Pressable>
          )}
        />
      )}
      <PlayerBar />
    </View>
  );
}

function PlayerBar() {
  const state = useSyncExternalStore(playback.subscribe, playback.getState, playback.getState);
  if (!state.track) return null;
  return (
    <View style={styles.player}>
      <Text style={styles.title} numberOfLines={1}>{state.track.title}</Text>
      <Text style={styles.meta} testID="time">
        {formatTime(state.position)}
        {state.duration > 0 && ` / ${formatTime(state.duration)}`}
        {state.loading && ' · Loading'}
      </Text>
      <View style={styles.controls}>
        <Button label={`-${SKIP_BACK_SECONDS}s`} onPress={() => playback.skip(-SKIP_BACK_SECONDS)} />
        <Button label={state.playing ? 'Pause' : 'Play'} onPress={playback.toggle} />
        <Button label={`+${SKIP_FORWARD_SECONDS}s`} onPress={() => playback.skip(SKIP_FORWARD_SECONDS)} />
      </View>
      <View style={styles.controls}>
        {RATES.map((rate) => (
          <Button key={rate} label={`${rate}x`} selected={rate === state.rate} onPress={() => playback.setRate(rate)} />
        ))}
      </View>
    </View>
  );
}

interface ButtonProps {
  label: string;
  onPress: () => void;
  selected?: boolean;
  disabled?: boolean;
}

function Button({ label, onPress, selected, disabled }: ButtonProps) {
  return (
    <Pressable
      style={[styles.button, selected && styles.selected]}
      onPress={onPress}
      disabled={disabled}
      accessibilityRole="button"
      accessibilityState={{ selected, disabled }}
    >
      <Text style={styles.buttonText}>{label}</Text>
    </Pressable>
  );
}

const styles = StyleSheet.create({
  screen: { flex: 1, backgroundColor: '#161718', paddingTop: 56, gap: 12 },
  form: { flexDirection: 'row', gap: 8, paddingHorizontal: 16 },
  input: { flex: 1, minWidth: 0, color: '#fff', backgroundColor: '#292b2e', borderRadius: 8, paddingHorizontal: 12, fontSize: 16 },
  error: { color: '#ff7b75', paddingHorizontal: 16 },
  list: { flex: 1 },
  header: { flexDirection: 'row', alignItems: 'center', gap: 12, padding: 16 },
  artwork: { width: 72, height: 72, borderRadius: 8 },
  heading: { flex: 1, color: '#fff', fontSize: 22, fontWeight: '700' },
  row: { paddingHorizontal: 16, paddingVertical: 12, gap: 4 },
  title: { color: '#fff', fontSize: 16, fontWeight: '500' },
  meta: { color: '#a3a8b0', fontSize: 13 },
  player: { marginTop: 'auto', padding: 16, paddingBottom: 40, gap: 10, backgroundColor: '#212325' },
  controls: { flexDirection: 'row', justifyContent: 'center', gap: 8 },
  button: { minHeight: 44, minWidth: 52, paddingHorizontal: 12, borderRadius: 8, backgroundColor: '#33363a', alignItems: 'center', justifyContent: 'center' },
  selected: { backgroundColor: '#c92f29' },
  buttonText: { color: '#fff', fontWeight: '600' },
});
