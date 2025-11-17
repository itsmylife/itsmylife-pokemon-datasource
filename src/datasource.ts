import { DataSourceInstanceSettings, CoreApp, ScopedVars } from '@grafana/data';
import { DataSourceWithBackend, getTemplateSrv } from '@grafana/runtime';

import { PokemonQuery, PokemonDataSourceOptions, DEFAULT_QUERY } from './types';

export class PokemonDataSource extends DataSourceWithBackend<PokemonQuery, PokemonDataSourceOptions> {
  constructor(instanceSettings: DataSourceInstanceSettings<PokemonDataSourceOptions>) {
    super(instanceSettings);
  }

  getDefaultQuery(_: CoreApp): Partial<PokemonQuery> {
    return DEFAULT_QUERY;
  }

  applyTemplateVariables(query: PokemonQuery, scopedVars: ScopedVars) {
    return {
      ...query,
      queryText: getTemplateSrv().replace(query.queryText, scopedVars),
    };
  }

  filterQuery(query: PokemonQuery): boolean {
    // if no query has been provided, prevent the query from being executed
    return !!query.queryText;
  }
}
