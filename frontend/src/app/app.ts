
import {
  Component, OnInit, ChangeDetectorRef } from '@angular/core';

import { DatePipe, DecimalPipe } from '@angular/common';
import { FormsModule } from '@angular/forms';

import { ConsumptionEvent } from './models/consumption-event';
import { Developer } from './services/developer';

interface ToolSummary {
  total_events: number;
  total_quantity: number;
  total_cost_usd: number;
}

interface MonthlySummary {
  developer_id: string;
  month: string;
  total_events: number;
  total_cost_usd: number;
  events_by_tool: {
    [tool: string]: ToolSummary;
  };
  last_activity: string | null;
}

@Component({
  selector: 'app-root',
  standalone: true,
  imports: [
    DatePipe,
    DecimalPipe,
    FormsModule
  ],
  templateUrl: './app.html',
  styleUrl: './app.css'
})
export class App implements OnInit {

  constructor(
    private developerService: Developer,
    private cdr: ChangeDetectorRef
  ) {}

  developerId = 'dev-123';
  selectedMonth = '2026-12';

  events: ConsumptionEvent[] = [];
  summary: MonthlySummary | null = null;

  tools: { name: string; data: ToolSummary }[] = [];

  ngOnInit(): void {
    this.loadDashboard();
  }

  loadDashboard(): void {
    this.summary = null;
    this.events = [];
    this.tools = [];

    this.loadEvents();
    this.loadSummary();
  }

  loadEvents(): void {
    this.developerService.getEvents(this.developerId).subscribe({
      next: (events) => {
        this.events = events;

        console.log('Eventos carregados:', events);

        this.cdr.detectChanges();
      },
      error: (error) => {
        console.error('Erro ao buscar eventos:', error);
        this.cdr.detectChanges();
      }
    });
  }

  loadSummary(): void {
    this.developerService
      .getSummary(this.developerId, this.selectedMonth)
      .subscribe({
        next: (summary: MonthlySummary) => {
          this.summary = summary;

          this.tools = Object.entries(summary.events_by_tool).map(
            ([name, data]) => ({
              name,
              data
            })
          );

          console.log('Resumo carregado:', summary);

          this.cdr.detectChanges();
        },
        error: (error) => {
          console.error('Erro ao buscar resumo:', error);
          this.cdr.detectChanges();
        }
      });
  }
}
