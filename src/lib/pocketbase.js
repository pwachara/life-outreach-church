import { PUBLIC_BASE_URL } from '$app/env/public'
import PocketBase from 'pocketbase'

//export const pb = new PocketBase('http://127.0.0.1:8090');
export const pb = new PocketBase(PUBLIC_BASE_URL)
