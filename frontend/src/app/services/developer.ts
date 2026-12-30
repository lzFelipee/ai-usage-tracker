import { Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable } from 'rxjs';

import { ConsumptionEvent } from '../models/consumption-event';

@Injectable({
  providedIn: 'root'
})
export class Developer {

  private apiUrl = 'http://localhost:8080';

  constructor(private http: HttpClient) {}

  getEvents(developerId: string): Observable<ConsumptionEvent[]> {
    return this.http.get<ConsumptionEvent[]>(
      `${this.apiUrl}/developers/${developerId}/events`
    );
  }

  getSummary(developerId: string, month: string): Observable<any> {
    return this.http.get(
      `${this.apiUrl}/developers/${developerId}/summary?month=${month}`
    );
  }
}