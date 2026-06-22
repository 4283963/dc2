import React, { useState, useEffect, useCallback } from 'react';
import { View, StyleSheet, StatusBar, AppState } from 'react-native';
import DeliveryMap from '../components/DeliveryMap';
import RoutePanel from '../components/RoutePanel';
import GpsStatusBar from '../components/GpsStatusBar';
import OpportunityBanner from '../components/OpportunityBanner';
import { wsService } from '../services/websocket';
import { locationService } from '../services/location';
import { RouteUpdate, Waypoint, Opportunity } from '../types';

const DEFAULT_LNG = 116.397428;
const DEFAULT_LAT = 39.90923;

type Props = {
  riderId: string;
};

export default function MapScreen({ riderId }: Props) {
  const [riderLng, setRiderLng] = useState(DEFAULT_LNG);
  const [riderLat, setRiderLat] = useState(DEFAULT_LAT);
  const [waypoints, setWaypoints] = useState<Waypoint[]>([]);
  const [isDrifting, setIsDrifting] = useState(false);
  const [opportunity, setOpportunity] = useState<Opportunity | null>(null);
  const [oppLoading, setOppLoading] = useState(false);

  const handleRouteUpdate = useCallback((route: RouteUpdate) => {
    setWaypoints(route.waypoints);
  }, []);

  const handleOpportunity = useCallback((opp: Opportunity) => {
    setOpportunity(opp);
  }, []);

  useEffect(() => {
    wsService.connect(riderId, handleRouteUpdate, handleOpportunity);
    locationService.start(riderId);

    return () => {
      wsService.disconnect();
      locationService.stop();
    };
  }, [riderId, handleRouteUpdate, handleOpportunity]);

  useEffect(() => {
    const handleAppState = (nextState: string) => {
      if (nextState === 'active') {
        locationService.start(riderId);
        wsService.connect(riderId, handleRouteUpdate, handleOpportunity);
      } else {
        locationService.stop();
        wsService.disconnect();
      }
    };

    const sub = AppState.addEventListener('change', handleAppState);
    return () => sub.remove();
  }, [riderId, handleRouteUpdate, handleOpportunity]);

  const handleOppAccept = useCallback(() => {
    setOppLoading(true);
    setTimeout(() => {
      setOpportunity(null);
      setOppLoading(false);
    }, 800);
  }, []);

  const handleOppReject = useCallback(() => {
    setOpportunity(null);
  }, []);

  return (
    <View style={styles.container}>
      <StatusBar barStyle="dark-content" />
      <OpportunityBanner
        opportunity={opportunity}
        riderId={riderId}
        onAccept={handleOppAccept}
        onReject={handleOppReject}
        isLoading={oppLoading}
      />
      <GpsStatusBar isDrifting={isDrifting} />
      <View style={styles.mapContainer}>
        <DeliveryMap
          riderLng={riderLng}
          riderLat={riderLat}
          waypoints={waypoints}
        />
      </View>
      <RoutePanel waypoints={waypoints} />
    </View>
  );
}

const styles = StyleSheet.create({
  container: {
    flex: 1,
    backgroundColor: '#f5f5f5',
  },
  mapContainer: {
    flex: 1,
  },
});
