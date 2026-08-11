package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

/** POST /robots/v0/jobs/translate-audio */
public suspend fun TranslateAudioApi.createTranslateAudioJob(
    body: CreateTranslateAudioJobRequest
): TranslateAudioJobResponse {
    return this.createTranslateAudioJob(body = body, options = RequestOptions())
}

/** POST /robots/v0/jobs/translate-audio */
public suspend fun TranslateAudioApi.createTranslateAudioJobWithResponse(
    body: CreateTranslateAudioJobRequest
): Pair<TranslateAudioJobResponse, Response> {
    return this.createTranslateAudioJobWithResponse(body = body, options = RequestOptions())
}

/** GET /robots/v0/jobs/translate-audio/{JOB_ID} */
public suspend fun TranslateAudioApi.getTranslateAudioJob(
    JOBID: String
): TranslateAudioJobResponse {
    return this.getTranslateAudioJob(JOBID = JOBID, options = RequestOptions())
}

/** GET /robots/v0/jobs/translate-audio/{JOB_ID} */
public suspend fun TranslateAudioApi.getTranslateAudioJobWithResponse(
    JOBID: String
): Pair<TranslateAudioJobResponse, Response> {
    return this.getTranslateAudioJobWithResponse(JOBID = JOBID, options = RequestOptions())
}
