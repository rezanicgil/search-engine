// FilterBar.jsx - Filter controls component
// Provides filtering options: content type, provider, date range, sorting

import { CONTENT_TYPES, SORT_OPTIONS, SORT_ORDERS } from '../utils/constants';

const FilterBar = ({ filters, onFilterChange, providers = [] }) => {
  const handleChange = (key, value) => {
    onFilterChange({ ...filters, [key]: value || null });
  };

  return (
    <div className="bg-white p-4 rounded-lg shadow-sm border border-gray-200 mb-6">
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
        {/* Content Type Filter */}
        <div>
          <label htmlFor="filter-type" className="block text-sm font-medium text-gray-700 mb-1">
            Content Type
          </label>
          <select
            id="filter-type"
            value={filters.type || ''}
            onChange={(e) => handleChange('type', e.target.value || null)}
            className="w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-blue-500 focus:border-blue-500 text-sm"
          >
            <option value="">All Types</option>
            <option value={CONTENT_TYPES.VIDEO}>Video</option>
            <option value={CONTENT_TYPES.ARTICLE}>Article</option>
          </select>
        </div>

        {/* Provider Filter */}
        <div>
          <label htmlFor="filter-provider" className="block text-sm font-medium text-gray-700 mb-1">
            Provider
          </label>
          <select
            id="filter-provider"
            value={filters.provider_id || ''}
            onChange={(e) => handleChange('provider_id', e.target.value ? parseInt(e.target.value) : null)}
            className="w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-blue-500 focus:border-blue-500 text-sm"
          >
            <option value="">All Providers</option>
            {providers.map((provider) => (
              <option key={provider.id} value={provider.id}>
                {provider.name}
              </option>
            ))}
          </select>
        </div>

        {/* Sort By */}
        <div>
          <label htmlFor="filter-sort" className="block text-sm font-medium text-gray-700 mb-1">
            Sort By
          </label>
          <select
            id="filter-sort"
            value={filters.sort_by || SORT_OPTIONS.SCORE}
            onChange={(e) => handleChange('sort_by', e.target.value)}
            className="w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-blue-500 focus:border-blue-500 text-sm"
          >
            <option value={SORT_OPTIONS.SCORE}>Popularity and freshness</option>
            <option value={SORT_OPTIONS.PUBLISHED_AT}>Published Date</option>
            <option value={SORT_OPTIONS.TITLE}>Title</option>
          </select>
        </div>

        {/* Sort Order */}
        <div>
          <label htmlFor="filter-order" className="block text-sm font-medium text-gray-700 mb-1">
            Order
          </label>
          <select
            id="filter-order"
            value={filters.sort_order || SORT_ORDERS.DESC}
            onChange={(e) => handleChange('sort_order', e.target.value)}
            className="w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-blue-500 focus:border-blue-500 text-sm"
          >
            <option value={SORT_ORDERS.DESC}>Descending</option>
            <option value={SORT_ORDERS.ASC}>Ascending</option>
          </select>
        </div>
      </div>

      {/* Date Range Filters */}
      <div className="grid grid-cols-1 md:grid-cols-2 gap-4 mt-4">
        <div>
          <label htmlFor="filter-start" className="block text-sm font-medium text-gray-700 mb-1">
            Start Date
          </label>
          <input
            id="filter-start"
            type="date"
            value={filters.start_date || ''}
            onChange={(e) => handleChange('start_date', e.target.value || null)}
            className="w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-blue-500 focus:border-blue-500 text-sm"
          />
        </div>
        <div>
          <label htmlFor="filter-end" className="block text-sm font-medium text-gray-700 mb-1">
            End Date
          </label>
          <input
            id="filter-end"
            type="date"
            value={filters.end_date || ''}
            onChange={(e) => handleChange('end_date', e.target.value || null)}
            className="w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-blue-500 focus:border-blue-500 text-sm"
          />
        </div>
      </div>
    </div>
  );
};

export default FilterBar;
