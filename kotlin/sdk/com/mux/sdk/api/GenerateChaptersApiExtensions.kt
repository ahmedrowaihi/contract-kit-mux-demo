package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

/** POST /robots/v0/jobs/generate-chapters */
public suspend fun GenerateChaptersApi.createGenerateChaptersJob(
    body: CreateGenerateChaptersJobRequest
): GenerateChaptersJobResponse {
    return this.createGenerateChaptersJob(body = body, options = RequestOptions())
}

/** POST /robots/v0/jobs/generate-chapters */
public suspend fun GenerateChaptersApi.createGenerateChaptersJobWithResponse(
    body: CreateGenerateChaptersJobRequest
): Pair<GenerateChaptersJobResponse, Response> {
    return this.createGenerateChaptersJobWithResponse(body = body, options = RequestOptions())
}

/** GET /robots/v0/jobs/generate-chapters/{JOB_ID} */
public suspend fun GenerateChaptersApi.getGenerateChaptersJob(
    JOBID: String
): GenerateChaptersJobResponse {
    return this.getGenerateChaptersJob(JOBID = JOBID, options = RequestOptions())
}

/** GET /robots/v0/jobs/generate-chapters/{JOB_ID} */
public suspend fun GenerateChaptersApi.getGenerateChaptersJobWithResponse(
    JOBID: String
): Pair<GenerateChaptersJobResponse, Response> {
    return this.getGenerateChaptersJobWithResponse(JOBID = JOBID, options = RequestOptions())
}
