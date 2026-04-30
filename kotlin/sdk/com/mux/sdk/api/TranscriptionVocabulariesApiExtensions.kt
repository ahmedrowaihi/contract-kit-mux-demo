package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

/** GET /video/v1/transcription-vocabularies */
public suspend fun TranscriptionVocabulariesApi.listTranscriptionVocabularies(
    limit: Int?,
    page: Int?
): ListTranscriptionVocabulariesResponse {
    return this.listTranscriptionVocabularies(limit = limit, page = page, options = RequestOptions())
}

/** GET /video/v1/transcription-vocabularies */
public suspend fun TranscriptionVocabulariesApi.listTranscriptionVocabulariesWithResponse(
    limit: Int?,
    page: Int?
): Pair<ListTranscriptionVocabulariesResponse, Response> {
    return this.listTranscriptionVocabulariesWithResponse(limit = limit, page = page, options = RequestOptions())
}

/** POST /video/v1/transcription-vocabularies */
public suspend fun TranscriptionVocabulariesApi.createTranscriptionVocabulary(
    body: CreateTranscriptionVocabularyRequest
): TranscriptionVocabularyResponse {
    return this.createTranscriptionVocabulary(body = body, options = RequestOptions())
}

/** POST /video/v1/transcription-vocabularies */
public suspend fun TranscriptionVocabulariesApi.createTranscriptionVocabularyWithResponse(
    body: CreateTranscriptionVocabularyRequest
): Pair<TranscriptionVocabularyResponse, Response> {
    return this.createTranscriptionVocabularyWithResponse(body = body, options = RequestOptions())
}

/** GET /video/v1/transcription-vocabularies/{TRANSCRIPTION_VOCABULARY_ID} */
public suspend fun TranscriptionVocabulariesApi.getTranscriptionVocabulary(
    TRANSCRIPTIONVOCABULARYID: String
): TranscriptionVocabularyResponse {
    return this.getTranscriptionVocabulary(TRANSCRIPTIONVOCABULARYID = TRANSCRIPTIONVOCABULARYID, options = RequestOptions())
}

/** GET /video/v1/transcription-vocabularies/{TRANSCRIPTION_VOCABULARY_ID} */
public suspend fun TranscriptionVocabulariesApi.getTranscriptionVocabularyWithResponse(
    TRANSCRIPTIONVOCABULARYID: String
): Pair<TranscriptionVocabularyResponse, Response> {
    return this.getTranscriptionVocabularyWithResponse(TRANSCRIPTIONVOCABULARYID = TRANSCRIPTIONVOCABULARYID, options = RequestOptions())
}

/** PUT /video/v1/transcription-vocabularies/{TRANSCRIPTION_VOCABULARY_ID} */
public suspend fun TranscriptionVocabulariesApi.updateTranscriptionVocabulary(
    TRANSCRIPTIONVOCABULARYID: String,
    body: UpdateTranscriptionVocabularyRequest
): TranscriptionVocabularyResponse {
    return this.updateTranscriptionVocabulary(TRANSCRIPTIONVOCABULARYID = TRANSCRIPTIONVOCABULARYID, body = body, options = RequestOptions())
}

/** PUT /video/v1/transcription-vocabularies/{TRANSCRIPTION_VOCABULARY_ID} */
public suspend fun TranscriptionVocabulariesApi.updateTranscriptionVocabularyWithResponse(
    TRANSCRIPTIONVOCABULARYID: String,
    body: UpdateTranscriptionVocabularyRequest
): Pair<TranscriptionVocabularyResponse, Response> {
    return this.updateTranscriptionVocabularyWithResponse(TRANSCRIPTIONVOCABULARYID = TRANSCRIPTIONVOCABULARYID, body = body, options = RequestOptions())
}

/** DELETE /video/v1/transcription-vocabularies/{TRANSCRIPTION_VOCABULARY_ID} */
public suspend fun TranscriptionVocabulariesApi.deleteTranscriptionVocabulary(
    TRANSCRIPTIONVOCABULARYID: String
) {
    this.deleteTranscriptionVocabulary(TRANSCRIPTIONVOCABULARYID = TRANSCRIPTIONVOCABULARYID, options = RequestOptions())
}

/** DELETE /video/v1/transcription-vocabularies/{TRANSCRIPTION_VOCABULARY_ID} */
public suspend fun TranscriptionVocabulariesApi.deleteTranscriptionVocabularyWithResponse(
    TRANSCRIPTIONVOCABULARYID: String
): Response {
    return this.deleteTranscriptionVocabularyWithResponse(TRANSCRIPTIONVOCABULARYID = TRANSCRIPTIONVOCABULARYID, options = RequestOptions())
}
