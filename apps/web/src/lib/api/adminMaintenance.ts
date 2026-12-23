// Maintenance mode for the administrator (#340, docs/contracts/maintenance/; server:
// internal/api/maintenance.go): the state with what only an admin sees, and the switch.
import { api } from './client';

export interface AdminMaintenance {
	active: boolean;
	message: string;
	until: string | null;
	since: string | null;
	/** QINQIN_MAINTENANCE keeps it on; it cannot be ended here. */
	forced: boolean;
	/** Writes that passed before maintenance began and are still running. */
	writesInFlight: number;
}

export interface MaintenanceChange {
	active: boolean;
	message?: string;
	until?: string | null;
}

/** GET /api/admin/maintenance: the maintenance mode and its message. */
export function getAdminMaintenance(): Promise<AdminMaintenance> {
	return api<AdminMaintenance, 'GET /api/admin/maintenance'>('/api/admin/maintenance');
}

/** PUT /api/admin/maintenance: turns maintenance mode on or off; returns the new state. */
export function putAdminMaintenance(change: MaintenanceChange): Promise<AdminMaintenance> {
	return api<AdminMaintenance, 'PUT /api/admin/maintenance'>('/api/admin/maintenance', {
		method: 'PUT',
		body: change
	});
}
