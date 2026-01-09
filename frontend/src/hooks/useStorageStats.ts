// import { useQuery } from '@tanstack/react-query';
// import { getStorageStats } from '../api/uploadService';
// import { useNotifier } from '../context/NotificationContext';
// import { isRateLimitError } from '../utils/errorHandler';

// export const useStorageStats = () => {
//   const { showError } = useNotifier();

//   return useQuery({
//     queryKey: ['storageStats'],
//     queryFn: getStorageStats,
//     onError: (error: any) => {
//       if (isRateLimitError(error)) {
//         showError(error, 'Rate Limit');
//       } else {
//         showError(error, 'Failed to load storage statistics');
//       }
//     },
//     retry: (failureCount, error) => {
//       if (isRateLimitError(error)) {
//         return false;
//       }
//       return failureCount < 3;
//     },
//   });
// };