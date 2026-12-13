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

export interface GraphPerson {
  id: string;
  profile_id?: string;
  claimed: boolean;
  owned_by_me: boolean;
  display_name: string;
  birth_date?: string;
  birth_precision?: DatePrecision;
  death_date?: string;
  death_precision?: DatePrecision;
}

export interface GraphUnion {
  id: string;
  partner1: string;
  partner2?: string;
}

export interface GraphUnionChild {
  id: string;
  union: string;
  child: string;
}

export interface GraphPortrait {
  id: string;
  collection_id: string;
  person_id: string;
  profile_id?: string;
  source: 'album' | 'tree';
  image: string;
  taken_at: string;
  date_precision: DatePrecision;
  caption?: string;
  uploaded_by: string;
  created: string;
}

export interface TreeGraphResponse {
  tree: TreeSummary & { role: 'owner' | 'member' };
  people: GraphPerson[];
  unions: GraphUnion[];
  union_children: GraphUnionChild[];
  portraits: GraphPortrait[];
}
