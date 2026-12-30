
import { Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable, map } from 'rxjs';

import { ConsumptionEvent } from '../models/consumption-event';

interface EventsResponse {
  items: ConsumptionEvent[];
}

@Injectable({
  providedIn: 'root'
})
export class Developer {

  private apiUrl = 'http://localhost:8080';

  constructor(private http: HttpClient) {}

  getEvents(developerId: string): Observable<ConsumptionEvent[]> {
    return this.http
      .get<EventsResponse>(
        `${this.apiUrl}/developers/${developerId}/events`
      )
      .pipe(
        map(response => response.items)
      );
  }

  getSummary(developerId: string, month: string): Observable<any> {
    return this.http.get(
      `${this.apiUrl}/developers/${developerId}/summary?month=${month}`
    );
  }
}
