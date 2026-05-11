export type Character = "xiaobai" | "xiaojimao";

export type PetStatus = "sleeping" | "working" | "eating" | "walking";

export const ALL_STATUSES: PetStatus[] = [
  "sleeping",
  "working",
  "eating",
  "walking",
];

export const ALL_CHARACTERS: Character[] = ["xiaobai", "xiaojimao"];

export type User = {
  id: string;
  nickname: string;
  character: Character;
};

export type Pair = {
  code: string;
  user_a_id: string;
  user_b_id?: string;
};

export type PartnerStatusUpdatedMessage = {
  type: "partner_status_updated";
  partner_character: Character;
  partner_status: PetStatus;
};

export type PartnerStatusResponse =
  | { paired: false }
  | {
      paired: true;
      partner_character: Character;
      partner_status: PetStatus;
    };
