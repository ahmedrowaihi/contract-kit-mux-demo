import Foundation

public extension TranslateAudioAPI {
    /// POST /robots/v0/jobs/translate-audio
    func createTranslateAudioJob(
        body: CreateTranslateAudioJobRequest
    ) async throws -> TranslateAudioJobResponse {
        return try await self.createTranslateAudioJob(body: body, options: RequestOptions())
    }

    /// POST /robots/v0/jobs/translate-audio
    func createTranslateAudioJobWithResponse(
        body: CreateTranslateAudioJobRequest
    ) async throws -> (TranslateAudioJobResponse, HTTPURLResponse) {
        return try await self.createTranslateAudioJobWithResponse(body: body, options: RequestOptions())
    }

    /// GET /robots/v0/jobs/translate-audio/{JOB_ID}
    func getTranslateAudioJob(
        JOBID: String
    ) async throws -> TranslateAudioJobResponse {
        return try await self.getTranslateAudioJob(JOBID: JOBID, options: RequestOptions())
    }

    /// GET /robots/v0/jobs/translate-audio/{JOB_ID}
    func getTranslateAudioJobWithResponse(
        JOBID: String
    ) async throws -> (TranslateAudioJobResponse, HTTPURLResponse) {
        return try await self.getTranslateAudioJobWithResponse(JOBID: JOBID, options: RequestOptions())
    }
}
