package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

/** POST /robots/v0/jobs/moderate */
public suspend fun ModerateApi.createModerateJob(
    body: CreateModerateJobRequest
): ModerateJobResponse {
    return this.createModerateJob(body = body, options = RequestOptions())
}

/** POST /robots/v0/jobs/moderate */
public suspend fun ModerateApi.createModerateJobWithResponse(
    body: CreateModerateJobRequest
): Pair<ModerateJobResponse, Response> {
    return this.createModerateJobWithResponse(body = body, options = RequestOptions())
}

/** GET /robots/v0/jobs/moderate/{JOB_ID} */
public suspend fun ModerateApi.getModerateJob(
    JOBID: String
): ModerateJobResponse {
    return this.getModerateJob(JOBID = JOBID, options = RequestOptions())
}

/** GET /robots/v0/jobs/moderate/{JOB_ID} */
public suspend fun ModerateApi.getModerateJobWithResponse(
    JOBID: String
): Pair<ModerateJobResponse, Response> {
    return this.getModerateJobWithResponse(JOBID = JOBID, options = RequestOptions())
}
