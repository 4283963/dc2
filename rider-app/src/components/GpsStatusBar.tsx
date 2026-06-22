import React from 'react';
import { View, Text, StyleSheet } from 'react-native';

type Props = {
  isDrifting: boolean;
};

export default function GpsStatusBar({ isDrifting }: Props) {
  if (!isDrifting) return null;

  return (
    <View style={styles.banner}>
      <Text style={styles.icon}>⚠️</Text>
      <Text style={styles.text}>GPS 信号不稳定，路线暂未更新</Text>
    </View>
  );
}

const styles = StyleSheet.create({
  banner: {
    flexDirection: 'row',
    alignItems: 'center',
    backgroundColor: '#FFF3E0',
    paddingVertical: 8,
    paddingHorizontal: 16,
    borderBottomWidth: 1,
    borderBottomColor: '#FFE0B2',
  },
  icon: {
    fontSize: 16,
    marginRight: 8,
  },
  text: {
    fontSize: 13,
    color: '#E65100',
    fontWeight: '500',
  },
});
