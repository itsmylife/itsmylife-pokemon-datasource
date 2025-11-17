import { DataSourceJsonData } from '@grafana/data';
import { DataQuery } from '@grafana/schema';

export type FilterType = 'type' | 'experience' | 'generation';

export interface PokemonFilters {
  type?: string;
  experience?: number;
  generation?: number;
}

export interface PokemonQuery extends DataQuery {
  queryText?: string;
  activeFilters: FilterType[];
  filters: PokemonFilters;
  limit?: number;
}

export const DEFAULT_QUERY: Partial<PokemonQuery> = {
  activeFilters: [],
  filters: {},
  limit: 20,
};

export interface DataPoint {
  Time: number;
  Value: number;
}

export interface DataSourceResponse {
  datapoints: DataPoint[];
}

/**
 * These are options configured for each DataSource instance
 */
export interface PokemonDataSourceOptions extends DataSourceJsonData {
  path?: string;
}

/**
 * Value that is used in the backend, but never sent over HTTP to the frontend
 */
export interface PokemonSecureJsonData {
  apiKey?: string;
}
