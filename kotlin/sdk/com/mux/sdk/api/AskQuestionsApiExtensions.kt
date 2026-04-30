package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

/** POST /robots/v0/jobs/ask-questions */
public suspend fun AskQuestionsApi.createAskQuestionsJob(
    body: CreateAskQuestionsJobRequest
): AskQuestionsJobResponse {
    return this.createAskQuestionsJob(body = body, options = RequestOptions())
}

/** POST /robots/v0/jobs/ask-questions */
public suspend fun AskQuestionsApi.createAskQuestionsJobWithResponse(
    body: CreateAskQuestionsJobRequest
): Pair<AskQuestionsJobResponse, Response> {
    return this.createAskQuestionsJobWithResponse(body = body, options = RequestOptions())
}

/** GET /robots/v0/jobs/ask-questions/{JOB_ID} */
public suspend fun AskQuestionsApi.getAskQuestionsJob(
    JOBID: String
): AskQuestionsJobResponse {
    return this.getAskQuestionsJob(JOBID = JOBID, options = RequestOptions())
}

/** GET /robots/v0/jobs/ask-questions/{JOB_ID} */
public suspend fun AskQuestionsApi.getAskQuestionsJobWithResponse(
    JOBID: String
): Pair<AskQuestionsJobResponse, Response> {
    return this.getAskQuestionsJobWithResponse(JOBID = JOBID, options = RequestOptions())
}
