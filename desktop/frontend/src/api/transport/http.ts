export async function json<T>(path:string,init?:RequestInit):Promise<T>{const response=await fetch(path,init);if(!response.ok)throw new Error(await response.text());return response.json()}
