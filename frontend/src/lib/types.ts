export type DatePrecision = 'day' | 'month' | 'year';

export type JoinRelationship = 'parent' | 'partner' | 'child';

export interface UserRecord {
  id: string;
  email: string;
  display_name: string;
}

export interface TreeSummary {
  id: string;
  name: string;
  invite_code: string;
  created?: string;
}

export interface CreateTreeResponse {
  tree: TreeSummary;
  membership_id: string;
  person_id: string;
}

export interface InvitePersonSummary {
  id: string;
  display_name: string;
  birth_date?: string;
  birth_precision?: DatePrecision;
  claimed: boolean;
}

export interface InvitePreviewResponse {
  tree: TreeSummary;
  already_member: boolean;
  unclaimed_placeholders: InvitePersonSummary[];
  existing_people: InvitePersonSummary[];
}

export interface JoinTreeResponse {
  tree_id: string;
  membership_id: string;
  person_id: string;
}
