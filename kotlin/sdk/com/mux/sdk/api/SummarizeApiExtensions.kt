package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

/** POST /robots/v0/jobs/summarize */
public suspend fun SummarizeApi.createSummarizeJob(
    body: CreateSummarizeJobRequest
): SummarizeJobResponse {
    return this.createSummarizeJob(body = body, options = RequestOptions())
}

/** POST /robots/v0/jobs/summarize */
public suspend fun SummarizeApi.createSummarizeJobWithResponse(
    body: CreateSummarizeJobRequest
): Pair<SummarizeJobResponse, Response> {
    return this.createSummarizeJobWithResponse(body = body, options = RequestOptions())
}

/** GET /robots/v0/jobs/summarize/{JOB_ID} */
public suspend fun SummarizeApi.getSummarizeJob(
    JOBID: String
): SummarizeJobResponse {
    return this.getSummarizeJob(JOBID = JOBID, options = RequestOptions())
}

/** GET /robots/v0/jobs/summarize/{JOB_ID} */
public suspend fun SummarizeApi.getSummarizeJobWithResponse(
    JOBID: String
): Pair<SummarizeJobResponse, Response> {
    return this.getSummarizeJobWithResponse(JOBID = JOBID, options = RequestOptions())
}
