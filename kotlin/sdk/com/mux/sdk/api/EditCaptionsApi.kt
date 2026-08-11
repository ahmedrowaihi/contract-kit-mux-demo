package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

public interface EditCaptionsApi {
    /** POST /robots/v0/jobs/edit-captions */
    suspend fun createEditCaptionsJob(
        body: CreateEditCaptionsJobRequest,
        options: RequestOptions
    ): EditCaptionsJobResponse

    /** POST /robots/v0/jobs/edit-captions */
    suspend fun createEditCaptionsJobWithResponse(
        body: CreateEditCaptionsJobRequest,
        options: RequestOptions
    ): Pair<EditCaptionsJobResponse, Response>

    /** GET /robots/v0/jobs/edit-captions/{JOB_ID} */
    suspend fun getEditCaptionsJob(
        JOBID: String,
        options: RequestOptions
    ): EditCaptionsJobResponse

    /** GET /robots/v0/jobs/edit-captions/{JOB_ID} */
    suspend fun getEditCaptionsJobWithResponse(
        JOBID: String,
        options: RequestOptions
    ): Pair<EditCaptionsJobResponse, Response>
}
