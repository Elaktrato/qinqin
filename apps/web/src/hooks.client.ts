// Client hooks: the first app module that runs. The default Trusted Types policy (#326) must exist before any sink is
// used (lib/security/trustedTypes.ts).
import { installDefaultPolicy } from '#lib/security/trustedTypes.ts';

installDefaultPolicy();
