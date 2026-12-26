// What the signed-in person may do, from /api/auth/me. This only decides
// what to show: the server checks every request itself.
const access = $state({ permissions: [] });

export function setPermissions(list) {
	access.permissions = list ?? [];
}

export const can = (...any) => any.some((p) => access.permissions.includes(p));
