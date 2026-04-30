package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

public interface AskQuestionsApi {
    /** POST /robots/v0/jobs/ask-questions */
    suspend fun createAskQuestionsJob(
        body: CreateAskQuestionsJobRequest,
        options: RequestOptions
    ): AskQuestionsJobResponse

    /** POST /robots/v0/jobs/ask-questions */
    suspend fun createAskQuestionsJobWithResponse(
        body: CreateAskQuestionsJobRequest,
        options: RequestOptions
    ): Pair<AskQuestionsJobResponse, Response>

    /** GET /robots/v0/jobs/ask-questions/{JOB_ID} */
    suspend fun getAskQuestionsJob(
        JOBID: String,
        options: RequestOptions
    ): AskQuestionsJobResponse

    /** GET /robots/v0/jobs/ask-questions/{JOB_ID} */
    suspend fun getAskQuestionsJobWithResponse(
        JOBID: String,
        options: RequestOptions
    ): Pair<AskQuestionsJobResponse, Response>
}
