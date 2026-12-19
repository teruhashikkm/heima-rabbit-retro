import {request} from '@/infra/http'
import type { ApiQuery } from '@/types/schema';

export async function getDetail(
    params: ApiQuery<'/goods', 'get'>
){
  return request(
    '/goods',
    'get',
    {params}
  )
}