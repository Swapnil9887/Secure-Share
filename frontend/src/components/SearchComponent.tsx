import React, { useState, useEffect } from 'react';
import { useQuery, keepPreviousData } from '@tanstack/react-query';
import { searchFiles, getFilterOptions } from '../api/searchService';
import type { SearchParams } from '../api/searchService';
import {
  Box, TextField, CircularProgress, Typography, Paper, List,
  ListItem, ListItemText, Divider, Select, MenuItem, InputLabel, FormControl, Pagination,
  useMediaQuery, useTheme
} from '@mui/material';

// --- TYPE DEFINITIONS ---
interface FileDocument {
  id: string;
  original_name: string;
  mime_type: string;
  size: number;
}

interface SearchResponse {
  results: FileDocument[] | null;
  total: number;
  total_pages: number;
  took_ms: number;
}

interface FilterOptions {
  mime_types: string[] | null;
  uploaders: string[] | null;
}
// --- END OF TYPE DEFINITIONS ---

/**
 * SearchComponent
 * - Text input with debounced search
 * - MIME type filter dropdown
 * - Displays search results with pagination
 * - Responsive for mobile/tablet layouts
 */
const SearchComponent: React.FC = () => {
  const theme = useTheme();
  const isMobile = useMediaQuery(theme.breakpoints.down('sm'));
  const isTablet = useMediaQuery(theme.breakpoints.down('md'));

  // --- Local state ---
  const [filters, setFilters] = useState<SearchParams>({ page: 1 });
  const [debouncedFilters, setDebouncedFilters] = useState<SearchParams>(filters);
  const [showResults, setShowResults] = useState(false);

  // --- Debounce the search input to reduce API calls ---
  useEffect(() => {
    if (filters.q && filters.q.trim() !== '') {
      setShowResults(true);
    } else {
      setShowResults(false);
    }

    const handler = setTimeout(() => setDebouncedFilters(filters), 500);

    return () => clearTimeout(handler);
  }, [filters]);

  // --- Fetch available filter options from API ---
  const { data: filterOptions, isLoading: filtersLoading } = useQuery<FilterOptions>({
    queryKey: ['searchFilters'],
    queryFn: getFilterOptions,
  });

  // --- Fetch search results based on filters ---
  const { data: searchResults, isLoading: searchLoading } = useQuery<SearchResponse>({
    queryKey: ['searchResults', debouncedFilters],
    queryFn: () => searchFiles(debouncedFilters),
    placeholderData: keepPreviousData,
    enabled: !!debouncedFilters.q && debouncedFilters.q.trim() !== '',
  });

  // --- Pagination handler ---
  const handlePageChange = (event: React.ChangeEvent<unknown>, value: number) => {
    setFilters(prev => ({ ...prev, page: value }));
  };

  return (
    <Paper sx={{ p: { xs: 2, sm: 3 }, mt: 4 }}>
      <Typography variant="h5" mb={2} fontSize={{ xs: '1.25rem', sm: '1.5rem' }}>
        Search Your Files
      </Typography>

      {/* --- Search input and filter controls --- */}
      <Box display="flex" gap={2} mb={2} flexWrap="wrap" alignItems="center" flexDirection={{ xs: 'column', sm: 'row' }}>
        <TextField
          label="Search by filename, tag, or content..."
          variant="outlined"
          value={filters.q || ''}
          onChange={(e) => setFilters(prev => ({ ...prev, q: e.target.value, page: 1 }))}
          sx={{ flexGrow: 1, minWidth: isMobile ? '100%' : '300px' }}
          size={isMobile ? "small" : "medium"}
        />

        {/* Show MIME type filter only when there is a search term */}
        {showResults && (
          <FormControl sx={{ minWidth: isMobile ? '100%' : '200px', mt: { xs: 1, sm: 0 } }}>
            <InputLabel>MIME Type</InputLabel>
            <Select
              value={filters.type || ''}
              label=""
              onChange={(e) => setFilters(prev => ({ ...prev, type: e.target.value, page: 1 }))}
              disabled={filtersLoading}
              size={isMobile ? "small" : "medium"}
            >
              <MenuItem value=""><em>All Types</em></MenuItem>
              {(filterOptions?.mime_types ?? []).map(type => (
                <MenuItem key={type} value={type}>{type}</MenuItem>
              ))}
            </Select>
          </FormControl>
        )}
      </Box>

      {/* --- Search results section --- */}
      {showResults && (
        <>
          <Divider sx={{ my: 2 }} />

          {/* Loading indicator */}
          {searchLoading && <CircularProgress />}

          {/* Results list */}
          {!searchLoading && searchResults && (
            <>
              <Typography variant="body2" color="text.secondary" mb={1}>
                Found {searchResults.total} results (took {searchResults.took_ms}ms)
              </Typography>

              <List sx={{ maxHeight: '400px', overflow: 'auto' }}>
                {(searchResults.results ?? []).map(file => (
                  <ListItem key={file.id} divider sx={{ px: { xs: 0.5, sm: 1 } }}>
                    <ListItemText
                      primary={file.original_name}
                      secondary={`Type: ${file.mime_type} | Size: ${file.size} bytes`}
                      primaryTypographyProps={{
                        fontSize: isMobile ? '0.875rem' : '1rem',
                        noWrap: true,
                        textOverflow: 'ellipsis'
                      }}
                      secondaryTypographyProps={{ fontSize: isMobile ? '0.75rem' : '0.875rem' }}
                    />
                  </ListItem>
                ))}
              </List>

              {/* Pagination */}
              {searchResults.total_pages > 1 && (
                <Box display="flex" justifyContent="center" mt={2}>
                  <Pagination
                    count={searchResults.total_pages}
                    page={filters.page}
                    onChange={handlePageChange}
                    color="primary"
                    size={isMobile ? "small" : "medium"}
                  />
                </Box>
              )}
            </>
          )}
        </>
      )}
    </Paper>
  );
};

export default SearchComponent;
