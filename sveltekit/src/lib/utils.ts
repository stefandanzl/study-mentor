import dayjs from 'dayjs';
import customParseFormat from 'dayjs/plugin/customParseFormat';
dayjs.extend(customParseFormat);

export function formatDateTime(value: string | undefined | null): string {
	if (!value) return '-';
	const d = dayjs(value);
	return d.isValid() ? d.format('DD.MM.YYYY HH:mm') : String(value);
}

export function formatDate(value: string | undefined | null): string {
	if (!value) return '-';
	const d = dayjs(value);
	return d.isValid() ? d.format('DD.MM.YYYY') : String(value);
}

export function formatMonth(value: string | undefined | null): string {
	if (!value) return '-';
	const d = dayjs(value);
	return d.isValid() ? d.format('MMMM YYYY') : String(value);
}

export function parseDateInput(value: string): string | undefined {
	if (!value) return undefined;
	const d = dayjs(value, 'DD.MM.YYYY', true);
	return d.isValid() ? d.format('YYYY-MM-DD') : undefined;
}

export function toDateTimeLocalInput(value: string | undefined | null): string {
	if (!value) return '';
	const d = dayjs(value);
	return d.isValid() ? d.format('YYYY-MM-DDTHH:mm') : String(value);
}

export function toDateInput(value: string | undefined | null): string {
	if (!value) return '';
	const d = dayjs(value);
	return d.isValid() ? d.format('YYYY-MM-DD') : String(value);
}

export function toIsoFromLocal(value: string | undefined | null): string | undefined {
	if (!value) return undefined;
	return dayjs(value).toISOString();
}
