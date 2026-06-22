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
  type: 'route_update';
  rider_id: string;
  seq: number;
  waypoints: Waypoint[];
};

export type Opportunity = {
  opportunity_id: string;
  order_id: string;
  merchant_name: string;
  merchant_lng: number;
  merchant_lat: number;
  customer_name: string;
  customer_lng: number;
  customer_lat: number;
  match_reason: 'same_store' | 'same_community' | 'good_detour';
  detour_meters: number;
  extra_earnings: number;
  added_total_eta_min: number;
  expires_at: number;
};

export type OpportunityPush = {
  type: 'opportunity_push';
  data: Opportunity;
};

export type WSMessage = RouteUpdate | OpportunityPush;

export type LocationReport = {
  rider_id: string;
  lng: number;
  lat: number;
  accuracy?: number;
};
