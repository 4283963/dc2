import React from 'react';
import { View, Text, StyleSheet } from 'react-native';
import MapView, { Marker, Polyline, Region } from 'react-native-maps';
import { Waypoint } from '../types';

const PICKUP_COLOR = '#FF6B35';
const DELIVERY_COLOR = '#1E88E5';
const ROUTE_COLOR = '#4CAF50';

type Props = {
  riderLng: number;
  riderLat: number;
  waypoints: Waypoint[];
};

function buildRouteCoords(wps: Waypoint[]) {
  return wps.map((w) => ({ latitude: w.lat, longitude: w.lng }));
}

function buildInitialRegion(lng: number, lat: number): Region {
  return {
    latitude: lat,
    longitude: lng,
    latitudeDelta: 0.05,
    longitudeDelta: 0.05,
  };
}

export default function DeliveryMap({ riderLng, riderLat, waypoints }: Props) {
  const coords = buildRouteCoords(waypoints);

  return (
    <MapView
      style={styles.map}
      initialRegion={buildInitialRegion(riderLng, riderLat)}
      showsUserLocation
      followsUserLocation
      showsTraffic
    >
      <Marker
        coordinate={{ latitude: riderLat, longitude: riderLng }}
        title="我的位置"
        pinColor="blue"
      />

      {waypoints.map((wp, idx) => (
        <Marker
          key={`${wp.order_id}-${wp.type}`}
          coordinate={{ latitude: wp.lat, longitude: wp.lng }}
          title={`${wp.seq}. ${wp.type === 'pickup' ? '取' : '送'} - ${wp.name}`}
          description={`${Math.round(wp.distance_m)}m | 订单 ${wp.order_id}`}
          pinColor={wp.type === 'pickup' ? PICKUP_COLOR : DELIVERY_COLOR}
        />
      ))}

      {coords.length >= 2 && (
        <Polyline
          coordinates={coords}
          strokeWidth={4}
          strokeColor={ROUTE_COLOR}
          lineDashPattern={[8, 4]}
        />
      )}
    </MapView>
  );
}

const styles = StyleSheet.create({
  map: {
    flex: 1,
  },
});
