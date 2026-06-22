import { LocationReport } from '../types';
import { Platform, PermissionsAndroid } from 'react-native';
import Geolocation from '@react-native-community/geolocation';

const API_BASE = __DEV__
  ? 'http://10.0.2.2:8080'
  : 'http://your-production-host:8080';

const LOCATION_INTERVAL_MS = 5000;

class LocationService {
  private watchId: number | null = null;
  private riderId: string = '';
  private isRunning = false;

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
        this._reportLocation({
          rider_id: this.riderId,
          lng: position.coords.longitude,
          lat: position.coords.latitude,
          accuracy: position.coords.accuracy ?? undefined,
        });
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
