import type { Principal } from "./auth.js";
export declare class AuditController {
    list(principal: Principal): {
        tenantId: string;
        data: {
            id: string;
            action: string;
        }[];
    };
}
