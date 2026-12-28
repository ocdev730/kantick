import { t } from '../i18n/index.svelte.ts';
import type { MessageKey } from '../i18n/messages.ts';

const ERROR_CODE_RE = /apperr:([a-z0-9_]+)/;

/**
 * Backend error codes (internal/apperr) mapped to frontend i18n messages.
 * Go returns "apperr:<code>: <english detail>"; the code is translated here
 * and the English detail stays available in logs.
 */
export const ERROR_KEYS: Record<string, MessageKey> = {
  date_invalid: 'error.dateInvalid',
  task_title_required: 'error.taskTitleRequired',
  task_duration_negative: 'error.taskDurationNegative',
  task_dates_inverted: 'error.taskDatesInverted',
  task_claimed: 'error.taskClaimed',
  actor_required: 'error.actorRequired',
  assignee_required: 'error.assigneeRequired',
  column_name_required: 'error.columnNameRequired',
  column_sort_invalid: 'error.columnSortInvalid',
  column_order_invalid: 'error.columnOrderInvalid',
  category_name_required: 'error.categoryNameRequired',
  hours_per_day_invalid: 'error.hoursPerDayInvalid',
  theme_invalid: 'error.themeInvalid',
  language_invalid: 'error.languageInvalid',
  duration_format_invalid: 'error.durationFormatInvalid',
  date_format_invalid: 'error.dateFormatInvalid',
  toast_position_invalid: 'error.toastPositionInvalid',
  metrics_format_invalid: 'error.metricsFormatInvalid',
  date_range_invalid: 'error.dateRangeInvalid',
  time_seconds_invalid: 'error.timeSecondsInvalid',
  time_source_invalid: 'error.timeSourceInvalid',
  timer_range_invalid: 'error.timerRangeInvalid',
  not_found: 'error.notFound',
  default_category_undeletable: 'error.defaultCategoryUndeletable',
  image_too_large: 'error.imageTooLarge',
  image_empty: 'error.imageEmpty',
  image_type_unsupported: 'error.imageTypeUnsupported',
  image_data_invalid: 'error.imageDataInvalid',
  duration_empty: 'error.durationEmpty',
  duration_token_invalid: 'error.durationTokenInvalid',
  duration_number_invalid: 'error.durationNumberInvalid',
  duration_unit_invalid: 'error.durationUnitInvalid',
  db_unavailable: 'error.dbUnavailable',
  startup_data_dir: 'error.startupDataDir',
  startup_create_dir: 'error.startupCreateDir',
  startup_open_db: 'error.startupOpenDB',
  startup_migrate_db: 'error.startupMigrateDB',
  startup_load_settings: 'error.startupLoadSettings',
};

function rawErrorMessage(error: unknown): string {
  if (error instanceof Error) return error.message;
  if (typeof error === 'string') return error;
  const maybe = error as { message?: unknown } | null;
  if (maybe && typeof maybe.message === 'string') return maybe.message;
  return String(error ?? 'Error desconocido');
}

/**
 * Extracts a readable message from an unknown error, translating backend
 * error codes through the active locale and falling back to the raw message.
 * @param error - Caught error.
 * @returns Message to display/log.
 */
export function errorMessage(error: unknown): string {
  const raw = rawErrorMessage(error);
  const match = ERROR_CODE_RE.exec(raw);
  if (!match) return raw;
  const key = ERROR_KEYS[match[1]];
  return key ? t(key) : raw;
}
