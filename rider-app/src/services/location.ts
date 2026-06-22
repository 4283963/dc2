import { LocationReport } from '../types';
import { Platform, PermissionsAndroid } from 'react-native';
import Geolocation from '@react-native-community/geolocation';

const API_BASE = __DEV__
  ? 'http://10.0.2.2:8080'
  : 'http://your-production-host:8080';

const LOCATION_INTERVAL_MS = 5000;
const MAX_SPEED_MPS = 16.7;
const MAX_JUMP_M = 2000;
const MAX_ACCURACY_M = 100;

type GpsPoint = {
  lng: number;
  lat: number;
  accuracy: number;
  timestamp: number;
};

class LocationService {
  private watchId: number | null = null;
  private riderId: string = '';
  private isRunning = false;
  private lastValidPoint: GpsPoint | null = null;
  private driftCount = 0;

  async requestPermission(): Promise<boolean> {
    if (Platform.OS === 'android') {
      const granted = await PermissionsAndroid.request(
        PermissionsAndroid.PERMISSIONS.ACCESS_FINE_LOCATION,
      );
      return granted === PermissionsAndroid.RESULTS.GRANTED;
    }
    return new Promise((resolve) => {
      Geolocation.requestAuthorization(
        () => resolve(true),
        () => resolve(false),
      );
    });
  }

  start(riderId: string) {
    if (this.isRunning) return;
    this.riderId = riderId;
    this.isRunning = true;

    this.watchId = Geolocation.watchPosition(
      (position) => {
        this._handlePosition(position);
      },
      (error) => {
        console.warn('[GPS] error:', error.message);
      },
      {
        interval: LOCATION_INTERVAL_MS,
        fastestInterval: LOCATION_INTERVAL_MS,
        distanceFilter: 10,
        enableHighAccuracy: true,
      },
    );
  }

  stop() {
    if (this.watchId !== null) {
      Geolocation.clearWatch(this.watchId);
      this.watchId = null;
    }
    this.isRunning = false;
    this.lastValidPoint = null;
    this.driftCount = 0;
  }

  private _handlePosition(position: GeolocationPosition) {
    const current: GpsPoint = {
      lng: position.coords.longitude,
      lat: position.coords.latitude,
      accuracy: position.coords.accuracy ?? 999,
      timestamp: position.timestamp,
    };

    if (current.accuracy > MAX_ACCURACY_M) {
      console.warn(
        `[GPS-Filter] accuracy ${current.accuracy.toFixed(0)}m > ${MAX_ACCURACY_M}m, dropping`,
      );
      this.driftCount++;
      return;
    }

    if (this.lastValidPoint) {
      const dist = this._haversine(
        this.lastValidPoint.lng,
        this.lastValidPoint.lat,
        current.lng,
        current.lat,
      );

      const dtSec = (current.timestamp - this.lastValidPoint.timestamp) / 1000;
      if (dtSec > 0) {
        const speed = dist / dtSec;
        if (speed > MAX_SPEED_MPS) {
          console.warn(
            `[GPS-Filter] speed ${(speed * 3.6).toFixed(1)}km/h > ${(MAX_SPEED_MPS * 3.6).toFixed(0)}km/h, dist=${dist.toFixed(0)}m, dropping`,
          );
          this.driftCount++;
          return;
        }
      }

      if (dist > MAX_JUMP_M) {
        console.warn(
          `[GPS-Filter] jump ${dist.toFixed(0)}m > ${MAX_JUMP_M}m, dropping`,
        );
        this.driftCount++;
        return;
      }
    }

    this.driftCount = 0;
    this.lastValidPoint = current;

    this._reportLocation({
      rider_id: this.riderId,
      lng: current.lng,
      lat: current.lat,
      accuracy: current.accuracy,
    });
  }

  private _haversine(lng1: number, lat1: number, lng2: number, lat2: number): number {
    const R = 6371000;
    const toRad = (d: number) => (d * Math.PI) / 180;
    const dLat = toRad(lat2 - lat1);
    const dLng = toRad(lng2 - lng1);
    const a =
      Math.sin(dLat / 2) ** 2 +
      Math.cos(toRad(lat1)) * Math.cos(toRad(lat2)) * Math.sin(dLng / 2) ** 2;
    return R * 2 * Math.atan2(Math.sqrt(a), Math.sqrt(1 - a));
  }

  private async _reportLocation(report: LocationReport) {
    try {
      const resp = await fetch(`${API_BASE}/api/v1/rider/location`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(report),
      });
      if (!resp.ok) {
        console.warn('[Location] report failed:', resp.status);
      }
    } catch (e) {
      console.warn('[Location] network error:', e);
    }
  }
}

export const locationService = new LocationService();
