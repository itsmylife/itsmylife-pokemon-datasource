import { DataSourcePlugin } from '@grafana/data';
import { PokemonDataSource } from './datasource';
import { ConfigEditor } from './components/ConfigEditor';
import { QueryEditor } from './components/QueryEditor';
import { PokemonQuery, PokemonDataSourceOptions } from './types';

export const plugin = new DataSourcePlugin<PokemonDataSource, PokemonQuery, PokemonDataSourceOptions>(PokemonDataSource)
  .setConfigEditor(ConfigEditor)
  .setQueryEditor(QueryEditor);
