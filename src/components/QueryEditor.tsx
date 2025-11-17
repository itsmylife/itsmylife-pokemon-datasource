import React, { ChangeEvent } from 'react';
import { InlineField, Input, Stack, Segment } from '@grafana/ui';
import { QueryEditorProps, SelectableValue } from '@grafana/data';
import { PokemonDataSource } from '../datasource';
import { PokemonDataSourceOptions, PokemonQuery, FilterType } from '../types';

type Props = QueryEditorProps<PokemonDataSource, PokemonQuery, PokemonDataSourceOptions>;

const FILTER_OPTIONS: Array<SelectableValue<FilterType>> = [
  { label: 'By Type', value: 'type' },
  { label: 'By Experience', value: 'experience' },
  { label: 'By Generation', value: 'generation' },
];

export function QueryEditor({ query, onChange, onRunQuery }: Props) {
  const { queryText, activeFilters = [], filters = {}, limit = 20 } = query;

  const onQueryTextChange = (event: ChangeEvent<HTMLInputElement>) => {
    onChange({ ...query, queryText: event.target.value });
  };

  const onLimitChange = (event: ChangeEvent<HTMLInputElement>) => {
    const newLimit = parseInt(event.target.value, 10) || 20;
    onChange({ ...query, limit: newLimit });
  };

  const onAddFilter = (value: SelectableValue<FilterType>) => {
    if (value.value && !activeFilters.includes(value.value)) {
      onChange({
        ...query,
        activeFilters: [...activeFilters, value.value],
      });
    }
  };

  const onRemoveFilter = (filterType: FilterType) => {
    const newActiveFilters = activeFilters.filter((f) => f !== filterType);
    const newFilters = { ...filters };
    delete newFilters[filterType];
    
    onChange({
      ...query,
      activeFilters: newActiveFilters,
      filters: newFilters,
    });
    onRunQuery();
  };

  const onFilterValueChange = (filterType: FilterType, value: string | number) => {
    onChange({
      ...query,
      filters: {
        ...filters,
        [filterType]: value,
      },
    });
  };

  const availableFilters = FILTER_OPTIONS.filter(
    (option) => !activeFilters.includes(option.value!)
  );

  const renderFilterInput = (filterType: FilterType) => {
    switch (filterType) {
      case 'type':
        return (
          <InlineField label="Type" key="type">
            <Input
              placeholder="e.g., fire, water, grass"
              value={filters.type || ''}
              onChange={(e: ChangeEvent<HTMLInputElement>) =>
                onFilterValueChange('type', e.target.value)
              }
              onBlur={onRunQuery}
              width={30}
            />
          </InlineField>
        );
      case 'experience':
        return (
          <InlineField label="Min Experience" key="experience">
            <Input
              type="number"
              placeholder="Min experience"
              value={filters.experience || ''}
              onChange={(e: ChangeEvent<HTMLInputElement>) =>
                onFilterValueChange('experience', parseInt(e.target.value, 10) || 0)
              }
              onBlur={onRunQuery}
              width={20}
            />
          </InlineField>
        );
      case 'generation':
        return (
          <InlineField label="Generation" key="generation">
            <Input
              type="number"
              placeholder="Generation number"
              value={filters.generation || ''}
              onChange={(e: ChangeEvent<HTMLInputElement>) =>
                onFilterValueChange('generation', parseInt(e.target.value, 10) || 0)
              }
              onBlur={onRunQuery}
              width={20}
              min={1}
            />
          </InlineField>
        );
      default:
        return null;
    }
  };

  return (
    <Stack direction="column" >
      <InlineField label="Pokemon Name" labelWidth={32} tooltip="Leave empty to get all Pokemon">
        <Input
          id="query-editor-query-text"
          onChange={onQueryTextChange}
          onBlur={onRunQuery}
          value={queryText || ''}
          placeholder="Enter a complete or partial Pokemon name (optional)"
          width={40}
        />
      </InlineField>

      <InlineField label="Response Limit" labelWidth={32} tooltip="Maximum number of results to return (default: 20)">
        <Input
          id="query-editor-limit"
          type="number"
          onChange={onLimitChange}
          onBlur={onRunQuery}
          value={limit}
          placeholder="20"
          width={20}
          min={1}
          max={1000}
        />
      </InlineField>

      <InlineField label="Filter" labelWidth={32}>
        <Stack gap={1} direction="row" wrap>
          {activeFilters.map((filterType) => {
            const option = FILTER_OPTIONS.find((o) => o.value === filterType);
            return (
              <Segment
                key={filterType}
                value={option}
                options={[]}
                onChange={() => onRemoveFilter(filterType)}
              />
            );
          })}
          {availableFilters.length > 0 && (
            <Segment
              value={{ label: '+ Add filter', value: undefined }}
              options={availableFilters}
              onChange={onAddFilter}
            />
          )}
        </Stack>
      </InlineField>

      {activeFilters.length > 0 && (
        <Stack gap={0} direction="column">
          {activeFilters.map((filterType) => renderFilterInput(filterType))}
        </Stack>
      )}
    </Stack>
  );
}
