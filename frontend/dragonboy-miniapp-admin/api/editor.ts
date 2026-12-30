import axios from '@/utils/axios';
import { getAuthHeader } from '@/utils/apiHelper';
import { ipNR } from '@/utils/ip';

export interface Post {
  id: number;
  title: string;
  url_anh: string;
  content: string;
  editor_id: number;
  editor_realname: string;
  status: string;
  create_at: string;
  update_at: string;
}

export interface PostResponse {
  post: Post;
}

export interface ListPostResponse {
  posts: Post[];
}

export interface CreatePostRequest {
  title: string;
  url_anh: string;
  content: string;
  editor_realname: string;
}

export interface UpdatePostRequest {
  id: number;
  title: string;
  url_anh: string;
  content: string;
}

export async function createPost(body: CreatePostRequest, token: string) {
  return axios.post<PostResponse>(`${ipNR}/editor/create-post`, body, getAuthHeader(token));
}

export async function getAllPosts(token: string) {
  return axios.get<ListPostResponse>(`${ipNR}/editor/all-posts`, getAuthHeader(token));
}

export async function getPostById(id: number, token: string) {
  return axios.get<PostResponse>(`${ipNR}/editor/post/${id}`, getAuthHeader(token));
}

export async function updatePost(body: UpdatePostRequest, token: string) {
  return axios.patch<PostResponse>(`${ipNR}/editor/update-post`, body, getAuthHeader(token));
}

export async function deletePost(id: number, token: string) {
  return axios.delete<PostResponse>(`${ipNR}/editor/delete-post`, {
    data: { id },
    ...getAuthHeader(token),
  });
}

// Chỉ Role.ADMIN được phép gọi (Role.EDITOR gọi sẽ bị RolesGuard chặn 403).
export async function lockPost(id: number, token: string) {
  return axios.patch<PostResponse>(`${ipNR}/editor/lock-post`, { id }, getAuthHeader(token));
}

export async function unlockPost(id: number, token: string) {
  return axios.patch<PostResponse>(`${ipNR}/editor/unlock-post`, { id }, getAuthHeader(token));
}

export async function getPostsByEditor(editorId: number, token: string) {
  return axios.get<ListPostResponse>(`${ipNR}/editor/by-editor`, {
    ...getAuthHeader(token),
    params: { editor_id: editorId },
  });
}
