# 🧊 Sistema de Gestão de Câmara Frigorífica

> **Status:** 🚧 *Projeto em desenvolvimento*  

## 📋 Descrição

Este projeto tem como objetivo desenvolver um **sistema de gestão para a câmara frigorífica** da empresa onde trabalho atualmente.  
O principal desafio é garantir um **controle eficiente do estoque**, considerando o **alto fluxo de movimentação**, **múltiplas equipas operando simultaneamente** e a **necessidade de aplicar o método FIFO (First In, First Out)** de forma rigorosa.

O sistema visa oferecer uma **visão clara e atualizada dos produtos armazenados**, permitindo melhor **organização física da câmara** e **otimização do tempo das equipas**.

---

## 🎯 Objetivos do Projeto

- ✅ Implementar um **backend em Go** para gerir as operações da câmara frigorífica.  
- ✅ Criar **APIs RESTful com Gin** para comunicação com aplicações externas.  
- 🚧 Desenvolver uma **interface web** intuitiva para uso das equipas.  
- ⏳ Avaliar integração com o **sistema de gestão industrial existente**.  
- ⏳ Aplicar o **método FIFO** de forma automatizada e confiável.  
- ⏳ Melhorar a **organização física e digital do estoque**.  

---

## 🧱 Tecnologias

- **Backend:** Go (Golang) + Gin Framework  
- **Frontend (planejado):** React, Vue ou Svelte (a definir)  
- **Banco de Dados:**  
  - (Em estudo) — atualmente o sistema industrial existente já gere os lotes e produtos.  
  - Avaliando soluções alternativas para armazenamento local (SQLite, PostgreSQL ou integração via API).  
- **Outros:** Docker, Git, REST APIs  

---

## 🧩 Funcionalidades

| Status | Funcionalidade |
|--------|----------------|
| ✅ Concluído | API base em Go com Gin |
| ✅ Concluído | Endpoints para cadastro e movimentação de produtos |
| 🚧 Em desenvolvimento | Lógica de gestão FIFO |
| 🚧 Em desenvolvimento | Painel web de monitorização |
| ⏳ Planejado | Integração com sistema industrial existente |
| ⏳ Planejado | Controle físico de localização de produtos na câmara |
| ⏳ Planejado | Gestão de equipas e permissões |

---

## 🧠 Desafios do Projeto

- Integração com o **sistema de gestão industrial**, sem acesso direto ao banco de dados.  
- Garantir **sincronização entre dados locais e dados do sistema central**.  
- Adaptar o **modelo de dados** para suportar o método FIFO e múltiplas equipas.  
- Manter **simplicidade e velocidade** na interface, mesmo em ambiente de uso intenso.  
