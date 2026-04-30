import Foundation

public extension TranscriptionVocabulariesAPI {
    /// GET /video/v1/transcription-vocabularies
    func listTranscriptionVocabularies(
        limit: Int32? = nil,
        page: Int32? = nil
    ) async throws -> ListTranscriptionVocabulariesResponse {
        return try await self.listTranscriptionVocabularies(limit: limit, page: page, options: RequestOptions())
    }

    /// GET /video/v1/transcription-vocabularies
    func listTranscriptionVocabulariesWithResponse(
        limit: Int32? = nil,
        page: Int32? = nil
    ) async throws -> (ListTranscriptionVocabulariesResponse, HTTPURLResponse) {
        return try await self.listTranscriptionVocabulariesWithResponse(limit: limit, page: page, options: RequestOptions())
    }

    /// POST /video/v1/transcription-vocabularies
    func createTranscriptionVocabulary(
        body: CreateTranscriptionVocabularyRequest
    ) async throws -> TranscriptionVocabularyResponse {
        return try await self.createTranscriptionVocabulary(body: body, options: RequestOptions())
    }

    /// POST /video/v1/transcription-vocabularies
    func createTranscriptionVocabularyWithResponse(
        body: CreateTranscriptionVocabularyRequest
    ) async throws -> (TranscriptionVocabularyResponse, HTTPURLResponse) {
        return try await self.createTranscriptionVocabularyWithResponse(body: body, options: RequestOptions())
    }

    /// GET /video/v1/transcription-vocabularies/{TRANSCRIPTION_VOCABULARY_ID}
    func getTranscriptionVocabulary(
        TRANSCRIPTIONVOCABULARYID: String
    ) async throws -> TranscriptionVocabularyResponse {
        return try await self.getTranscriptionVocabulary(TRANSCRIPTIONVOCABULARYID: TRANSCRIPTIONVOCABULARYID, options: RequestOptions())
    }

    /// GET /video/v1/transcription-vocabularies/{TRANSCRIPTION_VOCABULARY_ID}
    func getTranscriptionVocabularyWithResponse(
        TRANSCRIPTIONVOCABULARYID: String
    ) async throws -> (TranscriptionVocabularyResponse, HTTPURLResponse) {
        return try await self.getTranscriptionVocabularyWithResponse(TRANSCRIPTIONVOCABULARYID: TRANSCRIPTIONVOCABULARYID, options: RequestOptions())
    }

    /// PUT /video/v1/transcription-vocabularies/{TRANSCRIPTION_VOCABULARY_ID}
    func updateTranscriptionVocabulary(
        TRANSCRIPTIONVOCABULARYID: String,
        body: UpdateTranscriptionVocabularyRequest
    ) async throws -> TranscriptionVocabularyResponse {
        return try await self.updateTranscriptionVocabulary(TRANSCRIPTIONVOCABULARYID: TRANSCRIPTIONVOCABULARYID, body: body, options: RequestOptions())
    }

    /// PUT /video/v1/transcription-vocabularies/{TRANSCRIPTION_VOCABULARY_ID}
    func updateTranscriptionVocabularyWithResponse(
        TRANSCRIPTIONVOCABULARYID: String,
        body: UpdateTranscriptionVocabularyRequest
    ) async throws -> (TranscriptionVocabularyResponse, HTTPURLResponse) {
        return try await self.updateTranscriptionVocabularyWithResponse(TRANSCRIPTIONVOCABULARYID: TRANSCRIPTIONVOCABULARYID, body: body, options: RequestOptions())
    }

    /// DELETE /video/v1/transcription-vocabularies/{TRANSCRIPTION_VOCABULARY_ID}
    func deleteTranscriptionVocabulary(
        TRANSCRIPTIONVOCABULARYID: String
    ) async throws {
        try await self.deleteTranscriptionVocabulary(TRANSCRIPTIONVOCABULARYID: TRANSCRIPTIONVOCABULARYID, options: RequestOptions())
    }

    /// DELETE /video/v1/transcription-vocabularies/{TRANSCRIPTION_VOCABULARY_ID}
    func deleteTranscriptionVocabularyWithResponse(
        TRANSCRIPTIONVOCABULARYID: String
    ) async throws -> HTTPURLResponse {
        return try await self.deleteTranscriptionVocabularyWithResponse(TRANSCRIPTIONVOCABULARYID: TRANSCRIPTIONVOCABULARYID, options: RequestOptions())
    }
}
