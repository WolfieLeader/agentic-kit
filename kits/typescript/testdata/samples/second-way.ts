// A second way beside the first: each line marked "want" must be reported, and no other line.

/** @deprecated Use parse. */ // want: kit(no-second-way)
export const parseText = (text: string): number => Number(text);

export const parseV2 = (text: string): number => Number(text); // want: kit(no-second-way)

export type UserOld = { readonly name: string }; // want: kit(no-second-way)

export interface ClientLegacy { readonly url: string } // want: kit(no-second-way)

const total = 3;

export { total as totalV3 }; // want: kit(no-second-way)

export const isIPv4 = (text: string): boolean => text.includes(".");

export const threshold = 2;

export const makeBold = (text: string): string => `**${text}**`;
