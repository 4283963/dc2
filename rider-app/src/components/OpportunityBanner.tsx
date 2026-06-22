import React, { useState, useEffect, useMemo } from 'react';
import {
  View,
  Text,
  StyleSheet,
  TouchableOpacity,
  Animated,
  Vibration,
} from 'react-native';
import { Opportunity } from '../types';

type Props = {
  opportunity: Opportunity | null;
  riderId: string;
  onAccept: () => void;
  onReject: () => void;
  isLoading?: boolean;
};

function reasonText(reason: Opportunity['match_reason']): string {
  switch (reason) {
    case 'same_store':
      return '同店顺路';
    case 'same_community':
      return '同小区顺路';
    case 'good_detour':
    default:
      return '顺路';
  }
}

const API_BASE = __DEV__
  ? 'http://10.0.2.2:8080'
  : 'http://your-production-host:8080';

export default function OpportunityBanner({
  opportunity,
  riderId,
  onAccept,
  onReject,
  isLoading,
}: Props) {
  const [remainSec, setRemainSec] = useState(0);
  const [slideAnim] = useState(new Animated.Value(-120));

  const expiresAt = opportunity?.expires_at ?? 0;

  useEffect(() => {
    if (!opportunity) {
      setRemainSec(0);
      Animated.timing(slideAnim, {
        toValue: -120,
        duration: 300,
        useNativeDriver: true,
      }).start();
      return;
    }

    Vibration.vibrate([0, 200, 100, 200]);
    Animated.timing(slideAnim, {
      toValue: 0,
      duration: 350,
      useNativeDriver: true,
    }).start();

    const update = () => {
      const left = Math.max(0, expiresAt - Math.floor(Date.now() / 1000));
      setRemainSec(left);
      if (left <= 0) {
        onReject();
      }
    };
    update();
    const t = setInterval(update, 1000);
    return () => clearInterval(t);
  }, [opportunity, expiresAt, slideAnim, onReject]);

  const handleAccept = async () => {
    if (!opportunity) return;
    try {
      await fetch(`${API_BASE}/api/v1/rider/opportunities/accept`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          rider_id: riderId,
          opportunity_id: opportunity.opportunity_id,
        }),
      });
      onAccept();
    } catch (e) {
      console.warn('[Opp] accept error:', e);
    }
  };

  const handleReject = async () => {
    if (!opportunity) return;
    try {
      await fetch(`${API_BASE}/api/v1/rider/opportunities/reject`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          rider_id: riderId,
          opportunity_id: opportunity.opportunity_id,
          order_id: opportunity.order_id,
        }),
      });
      onReject();
    } catch (e) {
      console.warn('[Opp] reject error:', e);
    }
  };

  const urgencyColor = useMemo(() => {
    if (remainSec > 20) return '#FF6B35';
    if (remainSec > 10) return '#F44336';
    return '#D32F2F';
  }, [remainSec]);

  if (!opportunity) return null;

  return (
    <Animated.View
      style={[
        styles.wrapper,
        { transform: [{ translateY: slideAnim }] },
      ]}
    >
      <View style={styles.content}>
        <View style={styles.header}>
          <Text style={styles.badge}>✨ {reasonText(opportunity.match_reason)}单</Text>
          <Text style={[styles.countdown, { color: urgencyColor }]}>
            {remainSec}s
          </Text>
        </View>

        <Text style={styles.title}>
          发现顺路单 · 预计多赚
          <Text style={styles.money}> ¥{opportunity.extra_earnings.toFixed(1)}</Text>
        </Text>

        <View style={styles.detailRow}>
          <Text style={styles.detailItem}>📦 {opportunity.merchant_name}</Text>
          <Text style={styles.detailItem}>🏠 {opportunity.customer_name}</Text>
        </View>

        <View style={styles.metaRow}>
          <Text style={styles.metaText}>多绕{Math.round(opportunity.detour_meters)}m</Text>
          <Text style={styles.metaText}>+{opportunity.added_total_eta_min}分钟</Text>
        </View>

        <View style={styles.btnRow}>
          <TouchableOpacity
            style={styles.rejectBtn}
            onPress={handleReject}
            disabled={isLoading}
          >
            <Text style={styles.rejectText}>不接</Text>
          </TouchableOpacity>
          <TouchableOpacity
            style={styles.acceptBtn}
            onPress={handleAccept}
            disabled={isLoading}
          >
            <Text style={styles.acceptText}>
              {isLoading ? '接单中…' : '接受'}
            </Text>
          </TouchableOpacity>
        </View>
      </View>
    </Animated.View>
  );
}

const styles = StyleSheet.create({
  wrapper: {
    position: 'absolute',
    top: 0,
    left: 0,
    right: 0,
    zIndex: 100,
    paddingHorizontal: 12,
    paddingTop: 8,
  },
  content: {
    backgroundColor: '#fff',
    borderRadius: 16,
    padding: 14,
    shadowColor: '#000',
    shadowOpacity: 0.15,
    shadowRadius: 10,
    shadowOffset: { width: 0, height: 4 },
    elevation: 6,
  },
  header: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    alignItems: 'center',
    marginBottom: 6,
  },
  badge: {
    fontSize: 12,
    fontWeight: '600',
    color: '#FF6B35',
    backgroundColor: '#FFF3E0',
    paddingHorizontal: 8,
    paddingVertical: 3,
    borderRadius: 10,
  },
  countdown: {
    fontSize: 16,
    fontWeight: '800',
  },
  title: {
    fontSize: 16,
    fontWeight: '700',
    color: '#333',
    marginBottom: 8,
  },
  money: {
    color: '#E53935',
    fontSize: 18,
  },
  detailRow: {
    marginBottom: 6,
  },
  detailItem: {
    fontSize: 13,
    color: '#555',
    marginVertical: 1,
  },
  metaRow: {
    flexDirection: 'row',
    marginBottom: 12,
  },
  metaText: {
    fontSize: 12,
    color: '#888',
    marginRight: 16,
  },
  btnRow: {
    flexDirection: 'row',
  },
  rejectBtn: {
    flex: 1,
    paddingVertical: 10,
    backgroundColor: '#F5F5F5',
    borderRadius: 10,
    alignItems: 'center',
    marginRight: 8,
  },
  rejectText: {
    fontSize: 15,
    fontWeight: '600',
    color: '#666',
  },
  acceptBtn: {
    flex: 1,
    paddingVertical: 10,
    backgroundColor: '#4CAF50',
    borderRadius: 10,
    alignItems: 'center',
    marginLeft: 8,
  },
  acceptText: {
    fontSize: 15,
    fontWeight: '700',
    color: '#fff',
  },
});
