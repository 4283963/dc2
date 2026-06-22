import { RouteUpdate, Opportunity } from '../types';

const WS_BASE = __DEV__
  ? 'ws://10.0.2.2:8080'
  : 'ws://your-production-host:8080';

type RouteCallback = (route: RouteUpdate) => void;
type OppCallback = (opp: Opportunity) => void;

class WebSocketService {
  private ws: WebSocket | null = null;
  private riderId: string = '';
  private onRouteUpdate: RouteCallback | null = null;
  private onOpportunity: OppCallback | null = null;
  private reconnectTimer: ReturnType<typeof setTimeout> | null = null;
  private reconnectAttempts = 0;
  private maxReconnectAttempts = 10;

  connect(
    riderId: string,
    onRoute: RouteCallback,
    onOpp?: OppCallback,
  ) {
    this.riderId = riderId;
    this.onRouteUpdate = onRoute;
    this.onOpportunity = onOpp ?? null;
    this.reconnectAttempts = 0;
    this._connect();
  }

  private _connect() {
    if (this.ws) {
      this.ws.close();
    }

    const url = `${WS_BASE}/api/v1/rider/ws?rider_id=${this.riderId}`;
    this.ws = new WebSocket(url);

    this.ws.onopen = () => {
      console.log('[WS] connected, rider:', this.riderId);
      this.reconnectAttempts = 0;
    };

    this.ws.onmessage = (event) => {
      try {
        const msg = JSON.parse(event.data);
        const type = msg.type;
        if (type === 'route_update') {
          if (msg.waypoints && this.onRouteUpdate) {
            this.onRouteUpdate(msg as RouteUpdate);
          }
        } else if (type === 'opportunity_push' && msg.data) {
          if (this.onOpportunity) {
            this.onOpportunity(msg.data as Opportunity);
          }
        } else {
          console.warn('[WS] unknown msg type:', type);
        }
      } catch (e) {
        console.warn('[WS] parse error:', e);
      }
    };

    this.ws.onerror = (e) => {
      console.warn('[WS] error:', e);
    };

    this.ws.onclose = () => {
      console.log('[WS] closed');
      this._scheduleReconnect();
    };
  }

  private _scheduleReconnect() {
    if (this.reconnectAttempts >= this.maxReconnectAttempts) {
      console.warn('[WS] max reconnect attempts reached');
      return;
    }
    const delay = Math.min(1000 * Math.pow(2, this.reconnectAttempts), 30000);
    this.reconnectAttempts++;
    console.log(`[WS] reconnect in ${delay}ms (attempt ${this.reconnectAttempts})`);
    this.reconnectTimer = setTimeout(() => this._connect(), delay);
  }

  disconnect() {
    if (this.reconnectTimer) {
      clearTimeout(this.reconnectTimer);
      this.reconnectTimer = null;
    }
    if (this.ws) {
      this.ws.close();
      this.ws = null;
    }
  }
}

export const wsService = new WebSocketService();
