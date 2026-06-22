import React from 'react';
import { View, Text, StyleSheet, ScrollView } from 'react-native';
import { Waypoint } from '../types';

type Props = {
  waypoints: Waypoint[];
};

function formatDistance(m: number): string {
  if (m < 1000) return `${Math.round(m)}m`;
  return `${(m / 1000).toFixed(1)}km`;
}

export default function RoutePanel({ waypoints }: Props) {
  if (waypoints.length === 0) {
    return (
      <View style={styles.emptyContainer}>
        <Text style={styles.emptyText}>暂无配送任务</Text>
      </View>
    );
  }

  return (
    <ScrollView style={styles.container} contentContainerStyle={styles.content}>
      <Text style={styles.title}>配送路线</Text>
      {waypoints.map((wp, idx) => (
        <View key={`${wp.order_id}-${wp.type}`} style={styles.waypointRow}>
          <View style={styles.seqBadge}>
            <Text style={styles.seqText}>{wp.seq}</Text>
          </View>
          <View style={styles.info}>
            <Text style={styles.nameText}>
              {wp.type === 'pickup' ? '📦 取' : '🏠 送'} {wp.name}
            </Text>
            <Text style={styles.subText}>
              订单 {wp.order_id} · {formatDistance(wp.distance_m)}
            </Text>
          </View>
          {idx < waypoints.length - 1 && <View style={styles.connector} />}
        </View>
      ))}
    </ScrollView>
  );
}

const styles = StyleSheet.create({
  container: {
    maxHeight: 220,
    backgroundColor: '#fff',
    borderTopLeftRadius: 16,
    borderTopRightRadius: 16,
  },
  content: {
    padding: 16,
  },
  emptyContainer: {
    padding: 24,
    alignItems: 'center',
  },
  emptyText: {
    fontSize: 14,
    color: '#999',
  },
  title: {
    fontSize: 16,
    fontWeight: '700',
    marginBottom: 12,
    color: '#333',
  },
  waypointRow: {
    flexDirection: 'row',
    alignItems: 'center',
    paddingVertical: 8,
    position: 'relative',
  },
  seqBadge: {
    width: 28,
    height: 28,
    borderRadius: 14,
    backgroundColor: '#4CAF50',
    justifyContent: 'center',
    alignItems: 'center',
    marginRight: 12,
  },
  seqText: {
    color: '#fff',
    fontSize: 13,
    fontWeight: '700',
  },
  info: {
    flex: 1,
  },
  nameText: {
    fontSize: 14,
    fontWeight: '600',
    color: '#333',
  },
  subText: {
    fontSize: 12,
    color: '#888',
    marginTop: 2,
  },
  connector: {
    position: 'absolute',
    left: 13,
    top: 36,
    width: 2,
    height: 20,
    backgroundColor: '#ddd',
  },
});
