package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

/** POST /robots/v0/jobs/translate-captions */
public suspend fun TranslateCaptionsApi.createTranslateCaptionsJob(
    body: CreateTranslateCaptionsJobRequest
): TranslateCaptionsJobResponse {
    return this.createTranslateCaptionsJob(body = body, options = RequestOptions())
}

/** POST /robots/v0/jobs/translate-captions */
public suspend fun TranslateCaptionsApi.createTranslateCaptionsJobWithResponse(
    body: CreateTranslateCaptionsJobRequest
): Pair<TranslateCaptionsJobResponse, Response> {
    return this.createTranslateCaptionsJobWithResponse(body = body, options = RequestOptions())
}

/** GET /robots/v0/jobs/translate-captions/{JOB_ID} */
public suspend fun TranslateCaptionsApi.getTranslateCaptionsJob(
    JOBID: String
): TranslateCaptionsJobResponse {
    return this.getTranslateCaptionsJob(JOBID = JOBID, options = RequestOptions())
}

/** GET /robots/v0/jobs/translate-captions/{JOB_ID} */
public suspend fun TranslateCaptionsApi.getTranslateCaptionsJobWithResponse(
    JOBID: String
): Pair<TranslateCaptionsJobResponse, Response> {
    return this.getTranslateCaptionsJobWithResponse(JOBID = JOBID, options = RequestOptions())
}
