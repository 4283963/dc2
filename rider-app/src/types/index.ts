export type Waypoint = {
  order_id: string;
  type: 'pickup' | 'delivery';
  name: string;
  lng: number;
  lat: number;
  seq: number;
  distance_m: number;
};

export type RouteUpdate = {
  rider_id: string;
  seq: number;
  waypoints: Waypoint[];
};

export type LocationReport = {
  rider_id: string;
  lng: number;
  lat: number;
  accuracy?: number;
};
