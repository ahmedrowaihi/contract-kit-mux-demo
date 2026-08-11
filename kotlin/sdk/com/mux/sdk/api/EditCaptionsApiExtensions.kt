package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

/** POST /robots/v0/jobs/edit-captions */
public suspend fun EditCaptionsApi.createEditCaptionsJob(
    body: CreateEditCaptionsJobRequest
): EditCaptionsJobResponse {
    return this.createEditCaptionsJob(body = body, options = RequestOptions())
}

/** POST /robots/v0/jobs/edit-captions */
public suspend fun EditCaptionsApi.createEditCaptionsJobWithResponse(
    body: CreateEditCaptionsJobRequest
): Pair<EditCaptionsJobResponse, Response> {
    return this.createEditCaptionsJobWithResponse(body = body, options = RequestOptions())
}

/** GET /robots/v0/jobs/edit-captions/{JOB_ID} */
public suspend fun EditCaptionsApi.getEditCaptionsJob(
    JOBID: String
): EditCaptionsJobResponse {
    return this.getEditCaptionsJob(JOBID = JOBID, options = RequestOptions())
}

/** GET /robots/v0/jobs/edit-captions/{JOB_ID} */
public suspend fun EditCaptionsApi.getEditCaptionsJobWithResponse(
    JOBID: String
): Pair<EditCaptionsJobResponse, Response> {
    return this.getEditCaptionsJobWithResponse(JOBID = JOBID, options = RequestOptions())
}
