package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

/** POST /robots/v0/jobs/find-scenes */
public suspend fun FindScenesApi.createFindScenesJob(
    body: CreateFindScenesJobRequest
): FindScenesJobResponse {
    return this.createFindScenesJob(body = body, options = RequestOptions())
}

/** POST /robots/v0/jobs/find-scenes */
public suspend fun FindScenesApi.createFindScenesJobWithResponse(
    body: CreateFindScenesJobRequest
): Pair<FindScenesJobResponse, Response> {
    return this.createFindScenesJobWithResponse(body = body, options = RequestOptions())
}

/** GET /robots/v0/jobs/find-scenes/{JOB_ID} */
public suspend fun FindScenesApi.getFindScenesJob(
    JOBID: String
): FindScenesJobResponse {
    return this.getFindScenesJob(JOBID = JOBID, options = RequestOptions())
}

/** GET /robots/v0/jobs/find-scenes/{JOB_ID} */
public suspend fun FindScenesApi.getFindScenesJobWithResponse(
    JOBID: String
): Pair<FindScenesJobResponse, Response> {
    return this.getFindScenesJobWithResponse(JOBID = JOBID, options = RequestOptions())
}
