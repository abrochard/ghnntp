;;; package --- Summary

;;; Commentary:

;;; Code:

(setq gnus-select-method '(nntp "localhost" (nntp-port-number 1119)))
(setq gnus-use-full-window nil)

(defconst ghnntp-server-buffer "*ghnntp-server*")

(defcustom ghnntp-repo-list '()
  "List of repos for ghnntp to watch.")

;;;###autoload
(defun ghnntp-start-server ()
  (interactive)
  (let ((ghnntp-binary (expand-file-name "ghnntp/ghnntp" user-emacs-directory))
        (ghnntp-store-file (expand-file-name "ghnntp/store.json" user-emacs-directory))
        (ghnntp-repo-arg (mapconcat 'identity ghnntp-repo-list ",")))
    (make-process :name "ghnntp-server"
                  :buffer ghnntp-server-buffer
                  :command `(,ghnntp-binary "-store" ,ghnntp-store-file "-repos" ,ghnntp-repo-arg))))

;;;###autoload
(defun ghnntp-stop-server ()
  (interactive)
  (kill-process "ghnntp-server"))


(defun ghnntp-gnus-read-active-file-advice (&rest _args)
  "Advice to run `gnus-read-active-file` before `gnus-group-list-active`."
  (gnus-read-active-file t))

;; force A A command to do a full LIST refresh from server
(advice-add 'gnus-group-list-active :before #'ghnntp-gnus-read-active-file-advice)

(provide 'ghnntp)
;;; ghnntp.el ends here
