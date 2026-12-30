export interface ConsumptionEvent {
  event_id: string;
  tool: string;
  quantity: number;
  cost_usd: number;
  timestamp: string;
}