import { real } from './real';
import type { DataSource } from './types';

/** The one place the UI gets data from: the Connect API through @yari/api-client. */
export const data: DataSource = real;
export * from './types';
